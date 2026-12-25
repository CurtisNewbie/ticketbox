package remote

import (
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/loopback"
	"github.com/curtisnewbie/miso/miso"
)

func NormalizeBaseUrl(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "?#") {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", false
	}
	if u.Opaque != "" || u.User != nil || u.Host == "" || u.Hostname() == "" {
		return "", false
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", false
	}
	if u.Path != "" && u.Path != "/" {
		return "", false
	}
	if u.RawPath != "" && u.RawPath != "/" {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}

func ConfiguredBaseUrl(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	normalized, ok := NormalizeBaseUrl(raw)
	if !ok {
		return ""
	}
	return normalized
}

func RemoteListening() bool {
	return !loopback.IsLoopbackHost(miso.GetPropStr(miso.PropServerHost))
}

func ActualPort() int {
	if port := miso.GetPropInt(miso.PropServerActualPort); port > 0 {
		return port
	}
	return miso.GetPropInt(miso.PropServerPort)
}

func LanIPv4Addresses(rail miso.Rail) []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		rail.Warnf("Failed to list network interfaces for LAN IPv4 addresses: %v", err)
		return []string{}
	}
	sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].Index < ifaces[j].Index })
	ips := make([]string, 0)
	seen := map[string]bool{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			rail.Warnf("Failed to list addresses for network interface %s: %v", iface.Name, err)
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch a := addr.(type) {
			case *net.IPNet:
				ip = a.IP
			case *net.IPAddr:
				ip = a.IP
			}
			v4 := ip.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsUnspecified() || v4.IsLinkLocalUnicast() {
				continue
			}
			text := v4.String()
			if seen[text] {
				continue
			}
			seen[text] = true
			ips = append(ips, text)
		}
	}
	return ips
}

func LanOrigins(rail miso.Rail, port int) []string {
	ips := LanIPv4Addresses(rail)
	origins := make([]string, 0, len(ips))
	for _, text := range ips {
		if port > 0 {
			origins = append(origins, "https://"+net.JoinHostPort(text, strconv.Itoa(port)))
		} else {
			origins = append(origins, "https://"+text)
		}
	}
	return origins
}

func Candidates(rail miso.Rail, rawBase string) []string {
	if base := ConfiguredBaseUrl(rawBase); base != "" {
		return []string{base}
	}
	return LanOrigins(rail, ActualPort())
}
