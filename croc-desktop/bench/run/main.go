// Command run benchmarks croc variants over a rate-limited local link.
//
// Layout of one run: a croc relay listens on 127.0.0.1:<ports>; a throttling
// proxy listens on 127.0.0.2:<same ports> and forwards to it over one shared
// link. Sender and receiver use 127.0.0.2 as their relay, so every transferred
// byte crosses the limited link. The receiver's multicast group differs from
// the sender's so LAN discovery cannot bypass the proxy.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"croc-desktop/bench/datasets"
	"croc-desktop/bench/proxy"
)

// linkBuffer is the proxy's queue per direction in bytes (the -buffer flag).
var linkBuffer int64

type variant struct {
	name  string
	exe   string
	flags []string
}

func main() {
	var (
		variantsArg = flag.String("variants", "stock=tools/croc11.exe,nocompress=tools/croc11.exe:--no-compress", "comma list name=exe[:flag...]")
		ratesArg    = flag.String("rates", "1,10,50,500", "link rates in Mbit/s, 0 = unlimited")
		kindsArg    = flag.String("kinds", "all", "dataset kinds, comma list or 'all'")
		sizeMiB     = flag.Int64("size", 100, "maximum dataset size in MiB")
		targetSecs  = flag.Float64("secs", 15, "size each file so an uncompressed transfer lasts about this long at the link rate (0 = always -size)")
		reps        = flag.Int("reps", 3, "repetitions per cell")
		out         = flag.String("out", "bench/results/results.csv", "CSV output path")
		work        = flag.String("dir", `D:\croc-bench`, "scratch directory (needs size*3 free)")
		basePort    = flag.Int("port", 9109, "first relay port")
		timeout     = flag.Duration("timeout", 30*time.Minute, "per-transfer timeout")
		bufferArg   = flag.Float64("buffer", 0, "relay-like buffer per direction in MiB in front of the rate limit (0 = none; see proxy.NewBufferedLink)")
		fileArg     = flag.String("file", "", "send this existing file (a copy the caller made) instead of generated data; not deleted afterwards")
	)
	flag.Parse()
	linkBuffer = int64(*bufferArg * (1 << 20))
	keepAwake()

	variants, err := parseVariants(*variantsArg)
	check(err)
	var rates []float64
	for _, s := range strings.Split(*ratesArg, ",") {
		r, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		check(err)
		rates = append(rates, r)
	}
	kinds := datasets.AllKinds
	if *kindsArg != "all" {
		kinds = nil
		for _, s := range strings.Split(*kindsArg, ",") {
			kinds = append(kinds, datasets.Kind(strings.TrimSpace(s)))
		}
	}

	check(os.MkdirAll(*work, 0o755))
	check(os.MkdirAll(filepath.Dir(*out), 0o755))
	f, err := os.Create(*out)
	check(err)
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	check(w.Write([]string{"kind", "rate_mbps", "mode", "rep", "size_bytes", "seconds", "wire_bytes", "hash_ok", "send_cpu_s", "recv_cpu_s", "sender_mix"}))

	for _, k := range kinds {
		for _, mbps := range rates {
			var src string
			var size int64
			if *fileArg != "" {
				fi, err := os.Stat(*fileArg)
				check(err)
				src, size = *fileArg, fi.Size()
			} else {
				size = datasetSize(mbps, *sizeMiB<<20, *targetSecs)
				var err error
				src, err = datasets.Generate(*work, k, size)
				check(err)
			}
			want, err := fileHash(src)
			check(err)
			// Reps are the outer loop and variants the inner one, so the
			// variants alternate (ABAB...) and slow drift hits both equally.
			for rep := 1; rep <= *reps; rep++ {
				for _, v := range variants {
					sec, wire, ok, sendCPU, recvCPU, sendMix, err := runOnce(v, src, want, mbps, *basePort, *work, *timeout)
					if err != nil {
						fmt.Fprintf(os.Stderr, "FAIL %s %gMbps %s rep%d: %v\n", k, mbps, v.name, rep, err)
					}
					check(w.Write([]string{string(k), fmt.Sprint(mbps), v.name, fmt.Sprint(rep),
						fmt.Sprint(size), fmt.Sprintf("%.2f", sec), fmt.Sprint(wire), fmt.Sprint(ok),
						fmt.Sprintf("%.2f", sendCPU), fmt.Sprintf("%.2f", recvCPU), sendMix}))
					w.Flush()
					fmt.Printf("%-7s %6gMbps %-12s rep%d %7.2fs size=%dMiB wire=%d ok=%v mix=%s\n", k, mbps, v.name, rep, sec, size>>20, wire, ok, sendMix)
				}
			}
			if *fileArg == "" {
				os.Remove(src)
			}
		}
	}
}

// datasetSize returns the file size for a link rate: rate*secs bytes, clamped
// to [2 MiB, max]. A rate of 0 (unlimited) or secs <= 0 uses max.
func datasetSize(mbps float64, max int64, secs float64) int64 {
	if mbps <= 0 || secs <= 0 {
		return max
	}
	size := int64(mbps * 1e6 / 8 * secs)
	const min = 2 << 20
	if size < min {
		size = min
	}
	if size > max {
		size = max
	}
	return size
}

var mixRE = regexp.MustCompile(`mix=stored=(\d+) huffman=(\d+) s2=(\d+) zstd=(\d+)`)

// parseMix reads the sender's debug line "adaptive compression stats: ...
// mix=stored=N huffman=N s2=N zstd=N" (raw bytes per codec) and returns the
// share of each as "stored/huffman/s2/zstd" percent, e.g. "0/10/40/50". It
// returns "" when the line is absent, malformed or empty. The last line wins.
func parseMix(out string) string {
	ms := mixRE.FindAllStringSubmatch(out, -1)
	if len(ms) == 0 {
		return ""
	}
	m := ms[len(ms)-1]
	var v [4]float64
	var total float64
	for i := range v {
		n, err := strconv.ParseFloat(m[i+1], 64)
		if err != nil {
			return ""
		}
		v[i] = n
		total += n
	}
	if total == 0 {
		return ""
	}
	return fmt.Sprintf("%.0f/%.0f/%.0f/%.0f", 100*v[0]/total, 100*v[1]/total, 100*v[2]/total, 100*v[3]/total)
}

// cpuSeconds returns the user plus system CPU time a finished process used.
func cpuSeconds(ps *os.ProcessState) float64 {
	if ps == nil {
		return 0
	}
	return (ps.UserTime() + ps.SystemTime()).Seconds()
}

func runOnce(v variant, src, wantHash string, mbps float64, basePort int, work string, timeout time.Duration) (sec float64, wire int64, ok bool, sendCPU, recvCPU float64, sendMix string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var ports []string
	for i := 0; i < 5; i++ {
		ports = append(ports, strconv.Itoa(basePort+i))
	}
	// Raise the relay's admission limits: benchmarks join many rooms per minute and
	// the default 30 joins/min per source makes the relay answer "rate limited",
	// which the client reports as "flate: corrupt input".
	relay := exec.CommandContext(ctx, v.exe, "relay", "--host", "127.0.0.1", "--ports", strings.Join(ports, ","),
		"--source-join-limit", "100000", "--room-join-limit", "100000")
	if err = relay.Start(); err != nil {
		return
	}
	defer func() { cancel(); relay.Wait() }()

	link := proxy.NewBufferedLink(int64(mbps*1e6/8), linkBuffer)
	var proxies []*proxy.Proxy
	defer func() {
		for _, p := range proxies {
			p.Close()
		}
	}()
	for _, port := range ports {
		var p *proxy.Proxy
		for try := 0; try < 50; try++ { // wait for the relay to bind
			p, err = proxy.NewOnLink("127.0.0.2:"+port, "127.0.0.1:"+port, link)
			if err == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if err != nil {
			return
		}
		proxies = append(proxies, p)
	}
	time.Sleep(500 * time.Millisecond) // let the relay start listening

	recvDir, derr := os.MkdirTemp(work, "recv-")
	if derr != nil {
		err = derr
		return
	}
	defer os.RemoveAll(recvDir)
	cfg, _ := os.MkdirTemp(work, "cfg-")
	defer os.RemoveAll(cfg)

	code := fmt.Sprintf("bench-%d-%d", time.Now().UnixNano()%1e6, os.Getpid())
	relayAddr := "127.0.0.2:" + ports[0]
	common := []string{"--relay", relayAddr, "--pass", "pass123", "--yes", "--overwrite"}

	var vflags, venv []string // flags of the form env=K=V set environment variables instead
	for _, f := range v.flags {
		if strings.HasPrefix(f, "env=") {
			venv = append(venv, strings.TrimPrefix(f, "env="))
		} else {
			vflags = append(vflags, f)
		}
	}
	sendArgs := append(append(append([]string{}, common...), vflags...), "send", "--no-local", "--code", code, src)
	send := exec.CommandContext(ctx, v.exe, sendArgs...)
	send.Env = append(append(os.Environ(), venv...), "CROC_CONFIG_DIR="+filepath.Join(cfg, "s"))
	recv := exec.CommandContext(ctx, v.exe, append(append([]string{}, common...), "--multicast", "239.255.255.251")...)
	recv.Dir = recvDir
	recv.Env = append(os.Environ(), "CROC_SECRET="+code, "CROC_CONFIG_DIR="+filepath.Join(cfg, "r"))

	var sendOut bytes.Buffer // the sender logs its codec mix at debug level
	send.Stdout, send.Stderr = &sendOut, &sendOut
	if err = send.Start(); err != nil {
		return
	}
	time.Sleep(1500 * time.Millisecond) // sender registers its room on the relay
	start := time.Now()
	rout, rerr := recv.CombinedOutput()
	sec = time.Since(start).Seconds()
	send.Wait()
	sendCPU, recvCPU = cpuSeconds(send.ProcessState), cpuSeconds(recv.ProcessState)
	sendMix = parseMix(sendOut.String())
	wire = link.WireBytes()
	if rerr != nil {
		err = fmt.Errorf("receive: %v: %s", rerr, tail(string(rout)))
		return
	}
	got, herr := fileHash(filepath.Join(recvDir, filepath.Base(src)))
	if herr != nil {
		err = herr
		return
	}
	ok = got == wantHash
	return
}

func parseVariants(s string) ([]variant, error) {
	var out []variant
	for _, part := range strings.Split(s, ",") {
		name, rest, found := strings.Cut(part, "=")
		if !found {
			return nil, fmt.Errorf("bad variant %q", part)
		}
		// Keep a leading drive letter (D:) out of the flag separator split.
		drive := ""
		if len(rest) >= 2 && rest[1] == ':' {
			drive, rest = rest[:2], rest[2:]
		}
		parts := strings.Split(rest, ":")
		parts[0] = drive + parts[0]
		// Absolute: the receiver runs with its own working directory.
		exe, err := filepath.Abs(parts[0])
		if err != nil {
			return nil, err
		}
		out = append(out, variant{name: name, exe: exe, flags: parts[1:]})
	}
	return out, nil
}

func fileHash(p string) (string, error) {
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

func tail(s string) string {
	if len(s) > 300 {
		return s[len(s)-300:]
	}
	return s
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
