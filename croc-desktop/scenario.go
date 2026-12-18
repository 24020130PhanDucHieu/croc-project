package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"croc-desktop/bench/datasets"
	"croc-desktop/bench/proxy"

	"github.com/schollz/croc/v11/src/adapt"
	"github.com/schollz/croc/v11/src/croc"
)

// Scenario events emitted to the frontend (separate from bench:* so the quick
// benchmark and the compare view keep working unchanged).
const (
	eventScenarioStart    = "scenario:start"    // scenarioStart: a variant begins
	eventScenarioProgress = "scenario:progress" // benchProgress
	eventScenarioResult   = "scenario:result"   // scenarioResult
	eventScenarioDone     = "scenario:done"     // []scenarioResult
	eventScenarioError    = "scenario:error"    // string
)

// rateStep changes the link rate AtSec seconds after the receiver starts.
type rateStep struct {
	AtSec    float64 `json:"atSec"`
	RateMbps float64 `json:"rateMbps"`
}

// scenarioLink is one emulated network path. RateMbps 0 means unlimited. RTTMs
// is the round-trip time added by the emulator. Steps, when present, replace
// the rate over time (the first step is the starting rate).
type scenarioLink struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Desc     string     `json:"desc"`
	RateMbps float64    `json:"rateMbps"`
	RTTMs    int        `json:"rttMs"`
	Steps    []rateStep `json:"steps,omitempty"`
}

// scenarioVariant is one way of sending: croc's own compression, the desktop's
// adaptive engine, or the Croc-Adapt engine (optionally bundling folders).
type scenarioVariant struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Desc  string         `json:"desc"`
	Tech  croc.Technique `json:"-"`
	Adapt *adapt.Config  `json:"-"`
	// Bundle sends a folder of many small files as one archive.
	Bundle bool `json:"bundle"`
}

type scenarioCatalog struct {
	Links    []scenarioLink    `json:"links"`
	Variants []scenarioVariant `json:"variants"`
	Kinds    []string          `json:"kinds"`
}

type scenarioStart struct {
	Variant string `json:"variant"`
	Index   int    `json:"index"`
	Total   int    `json:"total"`
}

// scenarioResult extends benchResult with what the scenario view shows.
type scenarioResult struct {
	benchResult
	Link  string `json:"link"`
	Files int    `json:"files"`
	RTTMs int    `json:"rttMs"`
}

func scenarioLinkList() []scenarioLink {
	return []scenarioLink{
		{ID: "lan", Name: "LAN / không giới hạn", Desc: "Mạng nội bộ nhanh: tốc độ không bị giới hạn, độ trễ ~0.", RateMbps: 0},
		{ID: "100m", Name: "100 Mbps", Desc: "Cáp quang gia đình, độ trễ thấp.", RateMbps: 100},
		{ID: "50m", Name: "50 Mbps", Desc: "Wi-Fi/4G ổn định.", RateMbps: 50},
		{ID: "10m", Name: "10 Mbps", Desc: "Đường truyền chậm.", RateMbps: 10},
		{ID: "1m", Name: "1 Mbps", Desc: "Đường truyền rất chậm, nén càng nhiều càng có lợi.", RateMbps: 1},
		{ID: "wan-vn", Name: "Liên tỉnh: 20 Mbps, RTT 40 ms", Desc: "Hà Nội ↔ TP.HCM: băng thông vừa, độ trễ cao.", RateMbps: 20, RTTMs: 40},
		{ID: "wan-slow", Name: "WAN chậm: 10 Mbps, RTT 100 ms", Desc: "Đường quốc tế hoặc vệ tinh: trễ lớn, mỗi vòng trao đổi đều đắt.", RateMbps: 10, RTTMs: 100},
		{ID: "dynamic", Name: "Biến động: 50 → 2 → 50 Mbps", Desc: "Tốc độ tụt xuống 2 Mbps từ giây 1 đến giây 4 rồi hồi phục: thử khả năng thích nghi (dữ liệu nhỏ hoặc nén tốt có thể xong trước khi tụt).", RateMbps: 50, Steps: []rateStep{{0, 50}, {1, 2}, {4, 50}}},
	}
}

func adaptConfigFor(mode adapt.Mode) *adapt.Config {
	c := adapt.Config{Mode: mode, EnableT2: true, EnableT3: true, FixedBWMbps: 50, SampleEvery: 16}
	if mode == adapt.ModeV2 {
		c.EnableT1, c.EnableXform = true, true
	}
	return &c
}

func scenarioVariantList() []scenarioVariant {
	return []scenarioVariant{
		{ID: "legacy", Name: "croc gốc", Desc: "Nén nguyên file kiểu croc 11.5.4, không bộ điều khiển.", Adapt: adaptConfigFor(adapt.ModeOff)},
		{ID: "desktop", Name: "Thích ứng của UI", Desc: "Bộ điều khiển nén theo chunk có sẵn của ứng dụng.", Tech: croc.DefaultTechnique(), Adapt: adaptConfigFor(adapt.ModeOff)},
		{ID: "adapt-v1", Name: "Croc-Adapt v1", Desc: "Chọn codec theo chunk bằng mô hình chi phí (bản tái hiện).", Adapt: adaptConfigFor(adapt.ModeV1)},
		{ID: "adapt-v2", Name: "Croc-Adapt v2", Desc: "ChunkGate + ước lượng mạng + mô hình chi phí + biến đổi cấu trúc.", Adapt: adaptConfigFor(adapt.ModeV2)},
		{ID: "adapt-v2-bundle", Name: "Croc-Adapt v2 + gộp thư mục", Desc: "Như v2, và gộp thư mục nhiều file nhỏ thành một gói để tránh trao đổi riêng từng file.", Adapt: adaptConfigFor(adapt.ModeV2), Bundle: true},
	}
}

func scenarioKindNames() []string {
	return []string{"text", "log", "random", "zip", "mixed", "alt", "manyfiles"}
}

// GetScenarios lists the link scenarios, the sending variants and the datasets
// the scenario view offers.
func (a *App) GetScenarios() scenarioCatalog {
	return scenarioCatalog{Links: scenarioLinkList(), Variants: scenarioVariantList(), Kinds: scenarioKindNames()}
}

func findScenarioLink(id string) (scenarioLink, bool) {
	for _, l := range scenarioLinkList() {
		if l.ID == id {
			return l, true
		}
	}
	return scenarioLink{}, false
}

func findScenarioVariant(id string) (scenarioVariant, bool) {
	for _, v := range scenarioVariantList() {
		if v.ID == id {
			return v, true
		}
	}
	return scenarioVariant{}, false
}

// RunScenario sends the dataset through an emulated link once per chosen
// variant and reports each via scenario:* events. It holds the transfer slot,
// so it cannot overlap a real transfer; CancelBenchmark stops it.
func (a *App) RunScenario(linkID, kind string, sizeMB int, variantIDs []string) error {
	link, ok := findScenarioLink(linkID)
	if !ok {
		return fmt.Errorf("unknown link scenario %q", linkID)
	}
	if _, ok := scenarioKindOK(kind); !ok {
		return fmt.Errorf("unknown dataset %q", kind)
	}
	if sizeMB < 1 || sizeMB > 64 {
		return fmt.Errorf("size must be between 1 and 64 MB")
	}
	if len(variantIDs) == 0 {
		return fmt.Errorf("choose at least one variant")
	}
	var variants []scenarioVariant
	seen := map[string]bool{}
	for _, id := range variantIDs {
		v, ok := findScenarioVariant(id)
		if !ok {
			return fmt.Errorf("unknown variant %q", id)
		}
		if !seen[id] {
			seen[id] = true
			variants = append(variants, v)
		}
	}
	tctx, err := a.tm.tryStart(true)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(tctx)
	a.bench.mu.Lock()
	a.bench.cancel = cancel
	a.bench.mu.Unlock()
	a.logInfo("bench", "scenario %s: %s, %d MB, %d variants", link.ID, kind, sizeMB, len(variants))
	go func() {
		res, err := runScenario(ctx, link, kind, sizeMB, variants, a.tm.emitEvent)
		cancelled := ctx.Err() != nil
		cancel()
		a.bench.mu.Lock()
		a.bench.cancel = nil
		a.bench.mu.Unlock()
		a.tm.reset()
		if err != nil {
			if cancelled {
				err = fmt.Errorf("benchmark cancelled")
			}
			a.logError("bench", "scenario failed: %s", err)
			a.tm.emitEvent(eventScenarioError, err.Error())
			return
		}
		for _, r := range res {
			a.logInfo("bench", "%s on %s: %.2f s, %.2f MB/s, wire %d B, hash ok %v", r.Variant, r.Link, r.Seconds, r.MBps, r.WireBytes, r.HashOK)
		}
		a.tm.emitEvent(eventScenarioDone, res)
	}()
	return nil
}

func scenarioKindOK(kind string) (datasets.Kind, bool) {
	k := datasets.Kind(kind)
	for _, n := range scenarioKindNames() {
		if n == kind {
			return k, true
		}
	}
	return "", false
}

// runScenario generates the dataset once and runs every variant on it.
func runScenario(ctx context.Context, link scenarioLink, kind string, sizeMB int, variants []scenarioVariant,
	emit func(string, interface{})) ([]scenarioResult, error) {
	work, err := os.MkdirTemp("", "croc-desktop-scn-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	k, _ := scenarioKindOK(kind)
	src, err := datasets.Generate(work, k, int64(sizeMB)<<20)
	if err != nil {
		return nil, err
	}
	want, files, err := hashPath(src)
	if err != nil {
		return nil, err
	}
	var out []scenarioResult
	for i, v := range variants {
		emit(eventScenarioStart, scenarioStart{Variant: v.ID, Index: i, Total: len(variants)})
		r, err := runScenarioVariant(ctx, link, v, src, want, work, emit)
		if err != nil {
			return out, fmt.Errorf("%s: %w", v.ID, err)
		}
		r.Kind, r.RateMbps = kind, link.RateMbps
		sr := scenarioResult{benchResult: r, Link: link.ID, Files: files, RTTMs: link.RTTMs}
		emit(eventScenarioResult, sr)
		out = append(out, sr)
	}
	return out, nil
}

// hashPath returns a digest of a file, or of a folder's relative paths and
// contents, and how many files it covers.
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

// runScenarioVariant is runBenchVariant for a scenario link and a variant spec.
func runScenarioVariant(ctx context.Context, link scenarioLink, v scenarioVariant, src, wantHash, work string,
	emit func(string, interface{})) (benchResult, error) {
	res := benchResult{Variant: v.ID}
	size, err := pathSize(src)
	if err != nil {
		return res, err
	}
	res.SizeBytes = size

	ports, stopRelay, err := startBenchRelays(ctx)
	if err != nil {
		return res, err
	}
	defer stopRelay()
	link0 := link.RateMbps
	if len(link.Steps) > 0 {
		link0 = link.Steps[0].RateMbps
	}
	l := proxy.NewLink(int64(link0 * 1e6 / 8))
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
			return res, err
		}
		proxies = append(proxies, px)
	}

	recvDir, err := os.MkdirTemp(work, "recv-")
	if err != nil {
		return res, err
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
			Adapt:   v.Adapt,
			Monitor: benchMonitor,
		}
	}
	infoCtx := ctx
	if v.Bundle {
		infoCtx = croc.WithBundle(ctx)
	}
	// The bundle archive is written to the working directory: use the work dir.
	var files, empty []croc.FileInfo
	var folders int
	err = inDir(work, func() error {
		var e error
		files, empty, folders, e = croc.GetFilesInfoWithExactExclusionsContext(infoCtx, []string{src}, false, false, nil, nil)
		return e
	})
	if err != nil {
		return res, err
	}
	defer os.Remove(filepath.Join(work, filepath.Base(src)+".crocbundle.zip"))
	sender, err := croc.NewCtx(ctx, opts(true))
	if err != nil {
		return res, err
	}
	sender.SetHooks(&croc.Hooks{OnProgress: func(p croc.ProgressEvent) {
		emit(eventScenarioProgress, benchProgress{Variant: v.ID, BytesDone: p.BytesDone, BytesTotal: p.BytesTotal})
	}})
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
		return res, ctx.Err()
	case err := <-sendErr:
		return res, fmt.Errorf("send ended early: %v", err)
	case <-time.After(1500*time.Millisecond + 2*time.Duration(link.RTTMs)*time.Millisecond):
	}

	receiver, err := croc.NewCtx(ctx, opts(false))
	if err != nil {
		stopSender()
		return res, err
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
	res.Seconds = time.Since(start).Seconds()
	if recvErr != nil {
		stopSender()
		return res, fmt.Errorf("receive: %w", recvErr)
	}
	if err := <-sendErr; err != nil {
		return res, fmt.Errorf("send: %w", err)
	}
	res.WireBytes = l.WireBytes()
	if res.Seconds > 0 {
		res.MBps = float64(res.SizeBytes) / res.Seconds / 1e6
	}
	got, _, err := hashPath(filepath.Join(recvDir, filepath.Base(src)))
	if err != nil {
		return res, err
	}
	res.HashOK = got == wantHash
	if mix := sender.AdaptCodecMix(); len(mix) > 0 {
		res.CodecMix = mix
	} else if s := sender.CompressionStats(); s.RawBytes > 0 {
		res.CodecMix = make(map[string]int64, len(s.PerCodec))
		for k, n := range s.PerCodec {
			res.CodecMix[k.String()] = n
		}
	}
	return res, nil
}

// pathSize is the byte size of a file or of every file under a folder.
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
