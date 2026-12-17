// Command linkcmp runs one croc transfer in-process over a rate-limited local
// link with a relay-like buffer, and appends one CSV row: time, wire bytes,
// hash check and what the compression controller did (switches, stored chunks,
// link-estimate spread). It exists to compare two builds of the controller:
// build it once against each source tree and alternate the binaries.
//
//	linkcmp -file F -rate 160 -buffer 16 -mode adaptive -label new -out r.csv
//
// The relay and the limiting proxy run in this process on loopback; no network
// is touched. Mode "nocompress" sends with compression off.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"croc-desktop/bench/proxy"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/tcp"
)

const relayPass = "linkcmp-local" // a throwaway password for the loopback relay

func main() {
	var (
		file   = flag.String("file", "", "file to send (a copy; not modified)")
		rate   = flag.Float64("rate", 160, "link rate in Mbit/s")
		bufMiB = flag.Float64("buffer", 16, "relay-like buffer per direction in MiB (0 = none)")
		mode   = flag.String("mode", "adaptive", "adaptive | nocompress")
		label  = flag.String("label", "", "name of this build, copied to the CSV")
		rep    = flag.Int("rep", 1, "repetition number, copied to the CSV")
		out    = flag.String("out", "linkcmp.csv", "CSV file to append to")
		work   = flag.String("dir", `D:\croc-bench`, "scratch directory for the receiver")
		kind   = flag.String("kind", "", "data kind label, copied to the CSV")
	)
	flag.Parse()
	if *file == "" {
		fmt.Fprintln(os.Stderr, "-file is required")
		os.Exit(2)
	}
	row, err := run(*file, *rate, int64(*bufMiB*(1<<20)), *mode, *work)
	row.label, row.kind, row.rep, row.rate, row.bufMiB, row.mode = *label, *kind, *rep, *rate, *bufMiB, *mode
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
	}
	check(appendRow(*out, row, err))
	fmt.Printf("%s %s %gMbit buf=%gMiB rep%d: %.2fs wire=%d ok=%v chunks=%d stored=%d switches=%d link p10/p50/p90=%.1f/%.1f/%.1f MB/s mix %s\n",
		row.label, row.mode, row.rate, row.bufMiB, row.rep, row.seconds, row.wire, row.hashOK,
		row.chunks, row.stored, row.switches, row.link10/1e6, row.link50/1e6, row.link90/1e6, row.mix)
	if err != nil {
		os.Exit(1)
	}
}

type result struct {
	label, kind, mode  string
	rep                int
	rate, bufMiB       float64
	size               int64
	seconds            float64
	wire               int64
	hashOK             bool
	chunks, stored     int64
	switches, linkEvts int
	jumps, probes      int
	refreshes          int
	link10, link50     float64
	link90             float64
	mix                string // share of raw bytes per codec, percent
}

func run(src string, mbps float64, bufBytes int64, mode, work string) (res result, err error) {
	if err = os.MkdirAll(work, 0o755); err != nil {
		return
	}
	fi, err := os.Stat(src)
	if err != nil {
		return
	}
	res.size = fi.Size()
	want, err := sha(src)
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ports, err := freePorts(5)
	if err != nil {
		return
	}
	for _, p := range ports {
		go tcp.RunWithOptionsAsync("127.0.0.1", p, relayPass, tcp.WithCtx(ctx), tcp.WithLogLevel("error"),
			tcp.WithBanner(ports[1:]...), tcp.WithAdmissionLimits(10000, 10000, time.Minute))
	}
	for _, p := range ports {
		if err = waitListening("127.0.0.1:" + p); err != nil {
			return
		}
	}
	link := proxy.NewBufferedLink(int64(mbps*1e6/8), bufBytes)
	for _, p := range ports {
		px, perr := proxy.NewOnLink("127.0.0.2:"+p, "127.0.0.1:"+p, link)
		if perr != nil {
			return res, perr
		}
		defer px.Close()
	}
	recvDir, err := os.MkdirTemp(work, "lc-recv-")
	if err != nil {
		return
	}
	defer os.RemoveAll(recvDir)

	code := fmt.Sprintf("lc-%d-%d", time.Now().UnixNano()%1e9, os.Getpid())
	opts := func(sender bool) croc.Options {
		return croc.Options{
			IsSender: sender, SharedSecret: code,
			RelayAddress: "127.0.0.2:" + ports[0], RelayPorts: ports[1:], RelayPassword: relayPass,
			Curve: "p256", HashAlgorithm: "xxhash", DisableLocal: true, DisableTailcat: true,
			NoPrompt: true, DisableClipboard: true, Overwrite: true,
			NoCompress:   mode == "nocompress",
			Technique:    croc.DefaultTechnique(),
			TechniqueSet: true,
			Monitor:      true,
		}
	}
	files, empty, folders, err := croc.GetFilesInfoWithExactExclusionsContext(ctx, []string{src}, false, false, nil, nil)
	if err != nil {
		return
	}
	sender, err := croc.NewCtx(ctx, opts(true))
	if err != nil {
		return
	}
	sendErr := make(chan error, 1)
	go func() { sendErr <- sender.Send(files, empty, folders) }()

	// Poll the sender's controller while the transfer runs.
	stopPoll := make(chan struct{})
	polled := make(chan struct{})
	var links []float64
	go func() {
		defer close(polled)
		var seq int64
		tk := time.NewTicker(100 * time.Millisecond)
		defer tk.Stop()
		begin := time.Now()
		for {
			select {
			case <-stopPoll:
				return
			case <-tk.C:
			}
			s := sender.MonitorSnapshot(math.MaxInt64, seq)
			for _, d := range s.Decisions {
				seq = max(seq, d.Seq)
				switch d.Kind {
				case "switch":
					res.switches++
				case "link":
					res.linkEvts++
				case "jump":
					res.jumps++
				case "probe":
					res.probes++
				case "refresh":
					res.refreshes++
				}
			}
			if s.Controller != nil && s.Controller.Link > 0 && time.Since(begin) > 3*time.Second {
				links = append(links, s.Controller.Link)
			}
		}
	}()

	select {
	case err = <-sendErr:
		close(stopPoll)
		return res, fmt.Errorf("send ended early: %v", err)
	case <-time.After(1500 * time.Millisecond): // let the sender register its room
	}
	receiver, err := croc.NewCtx(ctx, opts(false))
	if err != nil {
		close(stopPoll)
		return
	}
	start := time.Now()
	recvErr := inDir(recvDir, receiver.Receive)
	res.seconds = time.Since(start).Seconds()
	if recvErr != nil {
		close(stopPoll)
		sender.Cancel()
		return res, fmt.Errorf("receive: %w", recvErr)
	}
	if err = <-sendErr; err != nil {
		close(stopPoll)
		return res, fmt.Errorf("send: %w", err)
	}
	close(stopPoll)
	<-polled
	res.wire = link.WireBytes()
	got, err := sha(filepath.Join(recvDir, filepath.Base(src)))
	if err != nil {
		return
	}
	res.hashOK = got == want
	st := sender.CompressionStats()
	res.chunks = st.Chunks
	res.stored = st.PerCodec[0] / (32 << 10) // CodecStored is 0: raw bytes / chunk size
	var tot int64
	for _, v := range st.PerCodec {
		tot += v
	}
	if tot > 0 {
		for _, k := range []compress.Codec{compress.CodecStored, compress.CodecHuffman, compress.CodecS2, compress.CodecZstd, compress.CodecZstdBest} {
			res.mix += fmt.Sprintf("%s=%.0f ", k, 100*float64(st.PerCodec[k])/float64(tot))
		}
	}
	sort.Float64s(links)
	if n := len(links); n > 0 {
		res.link10, res.link50, res.link90 = links[n/10], links[n/2], links[n*9/10]
	}
	return res, nil
}

func inDir(dir string, fn func() error) error {
	old, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}
	defer os.Chdir(old)
	return fn()
}

func sha(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func freePorts(n int) ([]string, error) {
	var ls []net.Listener
	defer func() {
		for _, l := range ls {
			l.Close()
		}
	}()
	var ports []string
	for i := 0; i < n; i++ {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		ls = append(ls, l)
		ports = append(ports, strconv.Itoa(l.Addr().(*net.TCPAddr).Port))
	}
	return ports, nil
}

func waitListening(addr string) error {
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond); err == nil {
			c.Close()
			return nil
		}
	}
	return fmt.Errorf("relay did not start on %s", addr)
}

var header = []string{"label", "kind", "mode", "rate_mbps", "buffer_mib", "rep", "size_bytes", "seconds", "mb_per_s", "wire_bytes",
	"hash_ok", "chunks", "stored_chunks", "switches", "link_events", "jumps", "probes", "refreshes",
	"link_p10_mbs", "link_p50_mbs", "link_p90_mbs", "mix_raw_pct", "error"}

func appendRow(path string, r result, runErr error) error {
	_, statErr := os.Stat(path)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if statErr != nil {
		w.Write(header)
	}
	errText := ""
	if runErr != nil {
		errText = runErr.Error()
	}
	mbs := 0.0
	if r.seconds > 0 {
		mbs = float64(r.size) / r.seconds / 1e6
	}
	w.Write([]string{r.label, r.kind, r.mode, fmt.Sprint(r.rate), fmt.Sprint(r.bufMiB), fmt.Sprint(r.rep), fmt.Sprint(r.size),
		fmt.Sprintf("%.2f", r.seconds), fmt.Sprintf("%.2f", mbs), fmt.Sprint(r.wire), fmt.Sprint(r.hashOK),
		fmt.Sprint(r.chunks), fmt.Sprint(r.stored), fmt.Sprint(r.switches), fmt.Sprint(r.linkEvts), fmt.Sprint(r.jumps),
		fmt.Sprint(r.probes), fmt.Sprint(r.refreshes),
		fmt.Sprintf("%.2f", r.link10/1e6), fmt.Sprintf("%.2f", r.link50/1e6), fmt.Sprintf("%.2f", r.link90/1e6), r.mix, errText})
	w.Flush()
	return w.Error()
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
