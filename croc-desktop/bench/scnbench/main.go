package main

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"croc-desktop/bench/datasets"
	"croc-desktop/bench/proxy"

	"github.com/schollz/croc/v11/src/adapt"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/tcp"
)

const benchPassword = "bench-pass"

type rateStep struct {
	AtSec    float64
	RateMbps float64
}

type linkSpec struct {
	ID       string
	RateMbps float64
	RTTMs    int
	Steps    []rateStep
}

type variantSpec struct {
	ID        string
	Tech      croc.Technique
	Adapt     *adapt.Config
	Bundle    bool
	ChunkSize int // bytes; 0 = default 32 KiB
}

type benchCase struct {
	Link     string
	Kind     string
	SizeMB   int
	Variants []string
}

func adaptConfigFor(mode adapt.Mode) *adapt.Config {
	c := adapt.Config{Mode: mode, EnableT2: true, EnableT3: true, FixedBWMbps: 50, SampleEvery: 16}
	if mode == adapt.ModeV2 {
		c.EnableT1, c.EnableXform = true, true
	}
	return &c
}

var links = map[string]linkSpec{
	"lan":      {ID: "lan", RateMbps: 0},
	"100m":     {ID: "100m", RateMbps: 100},
	"50m":      {ID: "50m", RateMbps: 50},
	"10m":      {ID: "10m", RateMbps: 10},
	"1m":       {ID: "1m", RateMbps: 1},
	"wan-vn":   {ID: "wan-vn", RateMbps: 20, RTTMs: 40},
	"wan-slow": {ID: "wan-slow", RateMbps: 10, RTTMs: 100},
	"dynamic":  {ID: "dynamic", RateMbps: 50, Steps: []rateStep{{0, 50}, {1, 2}, {4, 50}}},
}

var variants = map[string]variantSpec{
	"legacy":          {ID: "legacy", Adapt: adaptConfigFor(adapt.ModeOff)},
	"desktop":         {ID: "desktop", Tech: croc.DefaultTechnique(), Adapt: adaptConfigFor(adapt.ModeOff)},
	"desktop-128k":    {ID: "desktop-128k", Tech: croc.DefaultTechnique(), Adapt: adaptConfigFor(adapt.ModeOff), ChunkSize: 128 * 1024},
	"desktop-256k":    {ID: "desktop-256k", Tech: croc.DefaultTechnique(), Adapt: adaptConfigFor(adapt.ModeOff), ChunkSize: 256 * 1024},
	"desktop-1m":      {ID: "desktop-1m", Tech: croc.DefaultTechnique(), Adapt: adaptConfigFor(adapt.ModeOff), ChunkSize: 1024 * 1024},
	"adapt-v1":        {ID: "adapt-v1", Adapt: adaptConfigFor(adapt.ModeV1)},
	"adapt-v2":        {ID: "adapt-v2", Adapt: adaptConfigFor(adapt.ModeV2)},
	"adapt-v2-128k":   {ID: "adapt-v2-128k", Adapt: adaptConfigFor(adapt.ModeV2), ChunkSize: 128 * 1024},
	"adapt-v2-256k":   {ID: "adapt-v2-256k", Adapt: adaptConfigFor(adapt.ModeV2), ChunkSize: 256 * 1024},
	"adapt-v2-1m":     {ID: "adapt-v2-1m", Adapt: adaptConfigFor(adapt.ModeV2), ChunkSize: 1024 * 1024},
	"adapt-v2-bundle": {ID: "adapt-v2-bundle", Adapt: adaptConfigFor(adapt.ModeV2), Bundle: true},
}

func defaultCases() []benchCase {
	return []benchCase{
		{"lan", "text", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"lan", "log", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"lan", "alt", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"lan", "random", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"50m", "text", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"50m", "log", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"50m", "alt", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"50m", "mixed", 8, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"10m", "text", 4, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"10m", "alt", 4, []string{"legacy", "desktop", "adapt-v1", "adapt-v2"}},
		{"wan-vn", "text", 4, []string{"legacy", "desktop", "adapt-v2"}},
		{"wan-vn", "manyfiles", 4, []string{"legacy", "desktop", "adapt-v2", "adapt-v2-bundle"}},
		{"dynamic", "text", 8, []string{"legacy", "desktop", "adapt-v2"}},
		{"dynamic", "mixed", 8, []string{"legacy", "desktop", "adapt-v2"}},
	}
}

func fullMatrixCases() []benchCase {
	std := []string{"legacy", "desktop", "desktop-128k", "adapt-v2", "adapt-v2-128k"}
	lg := []string{"legacy", "desktop", "desktop-256k", "adapt-v2", "adapt-v2-256k"}
	return []benchCase{
		// 1 Mbps (slow link — keep file small so total runtime stays crisp)
		{"1m", "text", 1, std},
		{"1m", "log", 1, std},
		{"1m", "random", 1, []string{"legacy", "desktop", "adapt-v2"}},
		// 10 Mbps
		{"10m", "text", 1, std},
		{"10m", "text", 8, lg},
		{"10m", "mixed", 8, lg},
		// 50 Mbps
		{"50m", "text", 1, std},
		{"50m", "text", 8, lg},
		{"50m", "text", 32, lg},
		{"50m", "log", 32, lg},
		{"50m", "mixed", 32, lg},
		// 100 Mbps
		{"100m", "text", 8, lg},
		{"100m", "text", 32, lg},
		{"100m", "random", 32, lg},
		// LAN (unlimited)
		{"lan", "text", 32, lg},
		{"lan", "random", 32, lg},
		// WAN with RTT
		{"wan-vn", "text", 8, lg},
		{"wan-vn", "manyfiles", 4, []string{"legacy", "desktop", "adapt-v2", "adapt-v2-bundle"}},
		{"wan-slow", "text", 4, std},
		// Dynamic (50 -> 2 -> 50 Mbps)
		{"dynamic", "text", 8, lg},
		{"dynamic", "mixed", 8, lg},
	}
}

func slowCases() []benchCase {
	vs := []string{"legacy", "desktop-256k", "adapt-v2", "adapt-v2-256k", "adapt-v2-1m"}
	return []benchCase{
		{"1m", "text", 2, vs},
		{"1m", "log", 2, vs},
		{"10m", "text", 8, vs},
		{"10m", "log", 8, vs},
		{"wan-vn", "text", 8, vs},
		{"wan-slow", "text", 4, vs},
		{"50m", "text", 32, vs},
		{"50m", "log", 32, vs},
	}
}

func main() {
	outPath := flag.String("out", "bench/results/scenario_full.csv", "CSV output path")
	only := flag.String("only", "", "optional filter substring on link/kind")
	chunkKB := flag.Int("chunk", 0, "optional global chunk size override in KiB")
	matrix := flag.String("matrix", "default", "benchmark matrix: default | full | slow")
	numPorts := flag.Int("ports", 5, "total relay ports (1 control + N-1 data channels, max 9)")
	flag.Parse()

	var cases []benchCase
	switch *matrix {
	case "full":
		cases = fullMatrixCases()
	case "slow":
		cases = slowCases()
	default:
		cases = defaultCases()
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}
	f, err := os.Create(*outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create %s: %v\n", *outPath, err)
		os.Exit(1)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"link", "kind", "size_mb", "rtt_ms", "variant", "chunk_kb", "files", "size_bytes", "seconds", "mbps", "wire_bytes", "wire_ratio", "hash_ok", "codec_mix"})
	w.Flush()

	ctx := context.Background()
	for _, c := range cases {
		if *only != "" && !strings.Contains(c.Link+"/"+c.Kind, *only) {
			continue
		}
		link, ok := links[c.Link]
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown link %s\n", c.Link)
			continue
		}
		work, err := os.MkdirTemp("", "croc-scnbench-")
		if err != nil {
			fmt.Fprintf(os.Stderr, "tmpdir: %v\n", err)
			os.Exit(1)
		}
		src, err := datasets.Generate(work, datasets.Kind(c.Kind), int64(c.SizeMB)<<20)
		if err != nil {
			os.RemoveAll(work)
			fmt.Fprintf(os.Stderr, "generate %s/%dMB: %v\n", c.Kind, c.SizeMB, err)
			continue
		}
		want, files, err := hashPath(src)
		if err != nil {
			os.RemoveAll(work)
			fmt.Fprintf(os.Stderr, "hash %s: %v\n", src, err)
			continue
		}
		size, err := pathSize(src)
		if err != nil {
			os.RemoveAll(work)
			continue
		}
		for _, vid := range c.Variants {
			v := variants[vid]
			cs := v.ChunkSize
			if *chunkKB > 0 {
				cs = *chunkKB * 1024
			}
			effKB := 32
			if cs > 0 {
				effKB = cs / 1024
			}
			secs, mbps, wireBytes, hashOK, mix, err := runOne(ctx, link, v, src, want, size, work, cs, *numPorts)
			if err != nil {
				fmt.Printf("ERR  %-8s %-9s %2dMB %-15s %3dK: %v\n", c.Link, c.Kind, c.SizeMB, vid, effKB, err)
				continue
			}
			ratio := 0.0
			if size > 0 {
				ratio = float64(wireBytes) / float64(size)
			}
			mixStr := formatCodecMix(mix)
			fmt.Printf("OK   %-8s %-9s %2dMB %-15s %3dK %6.2fs %7.2f MB/s wire=%.3fx hash=%v %s\n",
				c.Link, c.Kind, c.SizeMB, vid, effKB, secs, mbps, ratio, hashOK, mixStr)
			_ = w.Write([]string{
				c.Link, c.Kind, strconv.Itoa(c.SizeMB), strconv.Itoa(link.RTTMs),
				vid, strconv.Itoa(effKB), strconv.Itoa(files), strconv.FormatInt(size, 10),
				fmt.Sprintf("%.3f", secs), fmt.Sprintf("%.2f", mbps),
				strconv.FormatInt(wireBytes, 10), fmt.Sprintf("%.3f", ratio),
				strconv.FormatBool(hashOK), mixStr,
			})
			w.Flush()
		}
		os.RemoveAll(work)
	}
	fmt.Printf("Saved results to %s\n", *outPath)
}

func runOne(ctx context.Context, link linkSpec, v variantSpec, src, wantHash string, size int64, work string, chunkSize, numPorts int) (float64, float64, int64, bool, map[string]int64, error) {
	ports, stopRelay, err := startBenchRelays(ctx, numPorts)
	if err != nil {
		return 0, 0, 0, false, nil, err
	}
	defer stopRelay()

	rate0 := link.RateMbps
	if len(link.Steps) > 0 {
		rate0 = link.Steps[0].RateMbps
	}
	l := proxy.NewLink(int64(rate0 * 1e6 / 8))
	l.SetDelay(time.Duration(link.RTTMs) * time.Millisecond / 2)
	var proxies []*proxy.Proxy
	defer func() {
		for _, p := range proxies {
			p.Close()
		}
	}()
	for _, p := range ports {
		px, err := proxy.NewOnLink("127.0.0.2:"+p, "127.0.0.1:"+p, l)
		if err != nil {
			return 0, 0, 0, false, nil, err
		}
		proxies = append(proxies, px)
	}

	recvDir, err := os.MkdirTemp(work, "recv-")
	if err != nil {
		return 0, 0, 0, false, nil, err
	}
	defer os.RemoveAll(recvDir)

	code := fmt.Sprintf("scn-%d-%s", time.Now().UnixNano()%1e9, v.ID)
	opts := func(sender bool) croc.Options {
		return croc.Options{
			IsSender: sender, SharedSecret: code,
			RelayAddress: "127.0.0.2:" + ports[0], RelayPorts: ports[1:], RelayPassword: benchPassword,
			Curve: "p256", HashAlgorithm: "xxhash", DisableLocal: true, DisableTailcat: true,
			NoPrompt: true, DisableClipboard: true, Overwrite: true,
			Technique: v.Tech, TechniqueSet: true,
			Adapt:     v.Adapt,
			ChunkSize: chunkSize,
			Monitor:   false,
		}
	}

	infoCtx := ctx
	if v.Bundle {
		infoCtx = croc.WithBundle(ctx)
	}
	var files, empty []croc.FileInfo
	var folders int
	err = inDir(work, func() error {
		var e error
		files, empty, folders, e = croc.GetFilesInfoWithExactExclusionsContext(infoCtx, []string{src}, false, false, nil, nil)
		return e
	})
	if err != nil {
		return 0, 0, 0, false, nil, err
	}
	defer os.Remove(filepath.Join(work, filepath.Base(src)+".crocbundle.zip"))

	sender, err := croc.NewCtx(ctx, opts(true))
	if err != nil {
		return 0, 0, 0, false, nil, err
	}
	sendErr := make(chan error, 1)
	go func() { sendErr <- sender.Send(files, empty, folders) }()
	stopSender := func() {
		sender.Cancel()
		select {
		case <-sendErr:
		case <-time.After(5 * time.Second):
		}
	}
	select {
	case <-ctx.Done():
		stopSender()
		return 0, 0, 0, false, nil, ctx.Err()
	case err := <-sendErr:
		return 0, 0, 0, false, nil, fmt.Errorf("send ended early: %v", err)
	case <-time.After(1500*time.Millisecond + 2*time.Duration(link.RTTMs)*time.Millisecond):
	}

	receiver, err := croc.NewCtx(ctx, opts(false))
	if err != nil {
		stopSender()
		return 0, 0, 0, false, nil, err
	}
	start := time.Now()
	stopSteps := make(chan struct{})
	if len(link.Steps) > 1 {
		go func() {
			for _, st := range link.Steps[1:] {
				wait := time.Until(start.Add(time.Duration(st.AtSec * float64(time.Second))))
				select {
				case <-time.After(wait):
					l.SetRate(int64(st.RateMbps * 1e6 / 8))
				case <-stopSteps:
					return
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	recvErr := inDir(recvDir, receiver.Receive)
	close(stopSteps)
	secs := time.Since(start).Seconds()
	if recvErr != nil {
		stopSender()
		return 0, 0, 0, false, nil, fmt.Errorf("receive: %w", recvErr)
	}
	if err := <-sendErr; err != nil {
		return 0, 0, 0, false, nil, fmt.Errorf("send: %w", err)
	}
	wireBytes := l.WireBytes()
	mbps := 0.0
	if secs > 0 {
		mbps = float64(size) / secs / 1e6
	}
	got, _, err := hashPath(filepath.Join(recvDir, filepath.Base(src)))
	if err != nil {
		return 0, 0, 0, false, nil, err
	}
	var mix map[string]int64
	if m := sender.AdaptCodecMix(); len(m) > 0 {
		mix = m
	} else if s := sender.CompressionStats(); s.RawBytes > 0 {
		mix = make(map[string]int64, len(s.PerCodec))
		for k, n := range s.PerCodec {
			mix[k.String()] = n
		}
	}
	return secs, mbps, wireBytes, got == wantHash, mix, nil
}

func startBenchRelays(ctx context.Context, count int) ([]string, func(), error) {
	if count < 2 {
		count = 2
	}
	if count > 9 {
		count = 9
	}
	var listeners []net.Listener
	ports := make([]string, 0, count)
	for i := 0; i < count; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			for _, l := range listeners {
				l.Close()
			}
			return nil, nil, err
		}
		listeners = append(listeners, ln)
		_, p, _ := net.SplitHostPort(ln.Addr().String())
		ports = append(ports, p)
	}
	for _, l := range listeners {
		l.Close()
	}
	rctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	banner := strings.Join(ports[1:], ",")
	for i, p := range ports {
		var banners []string
		if i == 0 {
			banners = append(banners, banner)
		}
		wg.Add(1)
		go func(portStr string, b ...string) {
			defer wg.Done()
			_ = tcp.RunCtx(rctx, "error", "127.0.0.1", portStr, benchPassword, b...)
		}(p, banners...)
	}
	time.Sleep(150 * time.Millisecond)
	return ports, func() {
		cancel()
		wg.Wait()
	}, nil
}

var dirMu sync.Mutex

func inDir(dir string, fn func() error) error {
	dirMu.Lock()
	defer dirMu.Unlock()
	prev, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}
	defer os.Chdir(prev)
	return fn()
}

func sha256File(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func hashPath(p string) (string, int, error) {
	st, err := os.Stat(p)
	if err != nil {
		return "", 0, err
	}
	if !st.IsDir() {
		h, err := sha256File(p)
		return h, 1, err
	}
	var rels []string
	err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(p, path)
		if err == nil {
			rels = append(rels, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		return "", 0, err
	}
	sort.Strings(rels)
	sum := sha256.New()
	for _, rel := range rels {
		h, err := sha256File(filepath.Join(p, filepath.FromSlash(rel)))
		if err != nil {
			return "", 0, err
		}
		fmt.Fprintf(sum, "%s\x00%s\n", rel, h)
	}
	return hex.EncodeToString(sum.Sum(nil)), len(rels), nil
}

func pathSize(p string) (int64, error) {
	st, err := os.Stat(p)
	if err != nil {
		return 0, err
	}
	if !st.IsDir() {
		return st.Size(), nil
	}
	var n int64
	err = filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			n += info.Size()
		}
		return err
	})
	return n, err
}

func formatCodecMix(m map[string]int64) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", k, m[k]))
	}
	return strings.Join(parts, ";")
}
