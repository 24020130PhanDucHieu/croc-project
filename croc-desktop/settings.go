package main

import (
	"net"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/schollz/croc/v11/src/adapt"
	"github.com/schollz/croc/v11/src/comm"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/models"
	"github.com/schollz/croc/v11/src/utils"
)

// SavedCode is a remembered receive code (favorite), managed from the
// Receive view.
type SavedCode struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

// Settings holds the user-configurable options shown in the Settings view.
// It maps onto croc.Options; see buildCrocOptions.
type Settings struct {
	RelayAddress   string      `json:"relayAddress"`
	RelayAddress6  string      `json:"relayAddress6"`
	RelayPassword  string      `json:"relayPassword"`
	Curve          string      `json:"curve"`
	HashAlgorithm  string      `json:"hashAlgorithm"`
	OnlyLocal      bool        `json:"onlyLocal"`
	DisableLocal   bool        `json:"disableLocal"`
	NoCompress     bool        `json:"noCompress"`
	Overwrite      bool        `json:"overwrite"`
	// ForceResend receives a file again even if the same content is already there.
	ForceResend    bool        `json:"forceResend"`
	DownloadDir    string      `json:"downloadDir"`
	Socks5         string      `json:"socks5"`
	HttpProxy      string      `json:"httpProxy"`
	ZipFolder      bool        `json:"zipFolder"`
	Exclude        string      `json:"exclude"`
	ThrottleUpload string      `json:"throttleUpload"`
	IP             string      `json:"ip"`
	Theme          string      `json:"theme"`    // system | light | dark
	Language       string      `json:"language"` // system | <locale>, e.g. en, zh-CN
	SavedCodes     []SavedCode `json:"savedCodes,omitempty"`
	// TraceChunks writes a CSV row per data chunk to the download folder
	// (monitor trace, capped at 50 MB per transfer).
	TraceChunks bool `json:"traceChunks,omitempty"`
	// Technique is the last set of compression techniques chosen in the Send tab.
	Technique *croc.Technique `json:"technique,omitempty"`
	// CompressEngine picks the compression engine for real transfers: "" or
	// "desktop" (the app's own adaptive compression), "adapt-v1", "adapt-v2" or
	// "adapt-v2-bundle" (Croc-Adapt, the last also bundling folders of many small
	// files). Croc-Adapt is used only when both peers choose it.
	CompressEngine string `json:"compressEngine,omitempty"`
}

// engineAdapt returns the Croc-Adapt configuration for a CompressEngine value,
// or nil when the app's own engine is selected (or the value is unknown).
func engineAdapt(engine string) *adapt.Config {
	switch engine {
	case "adapt-v1":
		return adaptConfigFor(adapt.ModeV1)
	case "adapt-v2", "adapt-v2-bundle":
		return adaptConfigFor(adapt.ModeV2)
	}
	return nil
}

// engineBundles reports whether the engine also bundles folders of small files.
func engineBundles(engine string) bool { return engine == "adapt-v2-bundle" }

var settingsMu sync.Mutex

// BuiltinRelay / BuiltinRelayPass let a private build point new installs at your
// own relay without putting the address or password in the repository:
//
//	-ldflags "-X main.BuiltinRelay=1.2.3.4:8080 -X main.BuiltinRelayPass=secret"
var (
	BuiltinRelay     = ""
	BuiltinRelayPass = ""
)

func defaultSettings() Settings {
	s := Settings{
		RelayAddress:  models.DEFAULT_RELAY,
		RelayAddress6: models.DEFAULT_RELAY6,
		RelayPassword: models.DEFAULT_PASSPHRASE,
		Curve:         "p256",
		HashAlgorithm: "xxhash",
		ForceResend:   true,
	}
	if BuiltinRelay != "" {
		s.RelayAddress = BuiltinRelay
		if BuiltinRelayPass != "" {
			s.RelayPassword = BuiltinRelayPass
		}
	}
	return s
}

func settingsFile() (string, error) {
	dir, err := utils.GetConfigDir(false)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "croc-desktop.json"), nil
}

// applyBuiltinRelay moves a saved setting that still points at the stock public
// relay or at this machine (leftovers of older builds) to the build's own
// relay. A relay the user chose themselves is left alone.
func applyBuiltinRelay(s *Settings) {
	if BuiltinRelay == "" {
		return
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(s.RelayAddress))
	if err != nil {
		host = strings.TrimSpace(s.RelayAddress)
	}
	if s.RelayAddress == "" || s.RelayAddress == models.DEFAULT_RELAY || isLoopbackHost(host) || isTailnetHost(host) {
		s.RelayAddress = BuiltinRelay
		s.RelayAddress6 = models.DEFAULT_RELAY6
		if BuiltinRelayPass != "" {
			s.RelayPassword = BuiltinRelayPass
		}
	}
}

// isTailnetHost reports a Tailscale address (100.64.0.0/10), left over from the
// removed embedded Tailnet feature.
func isTailnetHost(host string) bool {
	if strings.HasSuffix(strings.ToLower(host), ".ts.net") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return false
	}
	_, cgnat, _ := net.ParseCIDR("100.64.0.0/10")
	return cgnat.Contains(ip)
}

func loadSettings() Settings {
	s := defaultSettings()
	f, err := settingsFile()
	if err != nil {
		return s
	}
	b, err := os.ReadFile(f)
	fromLegacy := false
	if err != nil {
		// fall back to the pre-rename settings file (croc-gui → croc-desktop)
		legacy := filepath.Join(filepath.Dir(f), "croc-gui.json")
		if b, err = os.ReadFile(legacy); err != nil {
			return s
		}
		fromLegacy = true
	}
	// keep defaults for anything missing from the file
	_ = json.Unmarshal(b, &s)
	applyBuiltinRelay(&s)
	// one-shot migrate: persist under the current name so upgrades keep
	// working without relying on the legacy path forever
	if fromLegacy {
		_ = saveSettings(s)
	}
	return s
}

func saveSettings(s Settings) error {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	// make sure the config directory exists
	if _, err := utils.GetConfigDir(true); err != nil {
		return err
	}
	f, err := settingsFile()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f, b, 0o644)
}

// withProxySettings freezes routing for this transfer, including lingering
// cancelled dialers. Never mutate croc's CLI-oriented process-wide globals.
func withProxySettings(ctx context.Context, s Settings) context.Context {
	return comm.WithProxy(ctx, s.Socks5, s.HttpProxy)
}

// throttleRe matches croc's upload-limit syntax: a number with an optional
// k/m/g (kilobytes..gigabytes per second) suffix. croc panics on anything
// else, so invalid values are dropped here instead.
var throttleRe = regexp.MustCompile(`^\d+[kKmMgG]?$`)

func validThrottle(s string) bool {
	return s == "" || throttleRe.MatchString(strings.TrimSpace(s))
}

// splitExclude turns the comma-separated exclude setting into patterns.
func splitExclude(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// buildCrocOptions maps Settings onto croc.Options, mirroring the CLI wiring
// in src/cli/cli.go. Relay ports follow the CLI default (base 9009, 4 transfer
// ports).
func buildCrocOptions(s Settings, isSender bool) croc.Options {
	opts := croc.Options{
		IsSender:         isSender,
		RelayAddress:     s.RelayAddress,
		RelayAddress6:    s.RelayAddress6,
		RelayPorts:       []string{"9009", "9010", "9011", "9012"},
		RelayPassword:    s.RelayPassword,
		Curve:            s.Curve,
		HashAlgorithm:    s.HashAlgorithm,
		OnlyLocal:        s.OnlyLocal,
		DisableLocal:     s.DisableLocal,
		NoCompress:       s.NoCompress,
		Overwrite:        s.Overwrite,
		ZipFolder:        s.ZipFolder,
		Exclude:          splitExclude(s.Exclude),
		IP:               s.IP,
		NoPrompt:         true,
		DisableClipboard: true,
		// Preserve desktop relay/proxy routing instead of starting Tailcat/DERP.
		DisableTailcat: true,
	}
	if validThrottle(s.ThrottleUpload) {
		opts.ThrottleUpload = s.ThrottleUpload
	}
	if cfg := engineAdapt(s.CompressEngine); cfg != nil && !s.NoCompress {
		opts.Adapt = cfg
	}
	if opts.RelayPassword == "" {
		opts.RelayPassword = models.DEFAULT_PASSPHRASE
	}
	if opts.Curve == "" {
		opts.Curve = "p256"
	}
	if opts.HashAlgorithm == "" {
		opts.HashAlgorithm = "xxhash"
	}
	// same relay selection logic as the CLI: a custom relay disables the
	// counterpart address of the other IP family
	if opts.RelayAddress != models.DEFAULT_RELAY {
		opts.RelayAddress6 = ""
	} else if opts.RelayAddress6 != models.DEFAULT_RELAY6 {
		opts.RelayAddress = ""
	}
	return opts
}
