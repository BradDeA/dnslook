package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type DomainProfile struct {
	A     []net.IP
	AAAA  []net.IP
	MX    []*net.MX
	TXT   []string
	NS    []*net.NS
	CNAME string
}

type PrintOptions struct {
	aFlag     bool
	aaaaFlag  bool
	mxFlag    bool
	txtFlag   bool
	nsFlag    bool
	cnameFlag bool
}

func main() {
	aFlag := flag.Bool("a", false, "lookup A records")
	aaaaFlag := flag.Bool("aaaa", false, "lookup AAAA records")
	mxFlag := flag.Bool("mx", false, "lookup MX records")
	txtFlag := flag.Bool("txt", false, "lookup TXT records")
	nsFlag := flag.Bool("ns", false, "lookup NS records")
	cnameFlag := flag.Bool("cname", false, "lookup CNAME records")
	watchFlag := flag.Bool("watch", false, "start uptime monitor")
	jsonFlag := flag.Bool("json", false, "ouptut records in JSON")

	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Println("No Domain Provided")
		os.Exit(1)
	}
	domain := flag.Arg(0)

	opts := PrintOptions{
		aFlag:     *aFlag,
		aaaaFlag:  *aaaaFlag,
		mxFlag:    *mxFlag,
		txtFlag:   *txtFlag,
		nsFlag:    *nsFlag,
		cnameFlag: *cnameFlag,
	}

	if *watchFlag == true {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		CheckUptime(domain)
		for range ticker.C {
			CheckUptime(domain)
		}
	} else if *jsonFlag == true {
		bp, _ := BuildProfile(domain)
		data, err := json.MarshalIndent(bp, "", " ")
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(string(data))
	} else {
		bp, _ := BuildProfile(domain)
		PrintProfile(bp, domain, opts)
	}
}

func BuildProfile(domain string) (profile DomainProfile, err error) {
	d := strings.ToLower(domain)

	profile.A, profile.AAAA, _ = DomainARecords(d)
	profile.MX, _ = net.LookupMX(d)
	profile.TXT, _ = net.LookupTXT(d)
	profile.NS, _ = net.LookupNS(d)
	profile.CNAME, _ = net.LookupCNAME(d)
	profile.CNAME = strings.TrimSuffix(profile.CNAME, ".")
	if profile.CNAME == d {
		profile.CNAME = ""
	}
	return profile, nil
}

func DomainARecords(domain string) (a []net.IP, aaaa []net.IP, err error) {
	p := DomainProfile{}
	d := strings.ToLower(domain)

	arecords, err := net.LookupIP(d)
	if err != nil {
		return nil, nil, err
	}

	for _, r := range arecords {
		if r.To4() != nil {
			p.A = append(p.A, r)
		} else {
			p.AAAA = append(p.AAAA, r)
		}
	}
	return p.A, p.AAAA, nil
}

func PrintProfile(profile DomainProfile, domain string, opts PrintOptions) {
	all := !opts.aFlag && !opts.aaaaFlag && !opts.mxFlag && !opts.txtFlag && !opts.nsFlag && !opts.cnameFlag
	if all || opts.aFlag {
		aStrings := ToString(profile.A, func(ip net.IP) string { return ip.String() })
		PrintLine("A Records:", aStrings)
	}
	if all || opts.aaaaFlag {
		aaaaStrings := ToString(profile.AAAA, func(ip net.IP) string { return ip.String() })
		PrintLine("AAAA Records:", aaaaStrings)
	}
	if all || opts.mxFlag {
		mxStrings := ToString(profile.MX, func(mx *net.MX) string { return fmt.Sprintf("Host: %s | Priority: %d", mx.Host, mx.Pref) })
		PrintLine("MX Records:", mxStrings)
	}
	if all || opts.txtFlag {
		fmt.Println("TXT Records:")
		for _, t := range profile.TXT {
			fmt.Println(t)
		}
	}
	if all || opts.nsFlag {
		nsStrings := ToString(profile.NS, func(ns *net.NS) string { return fmt.Sprintf("%s", ns.Host) })
		PrintLine("NS Records:", nsStrings)
	}
	if all || opts.cnameFlag {
		if profile.CNAME == "" {
			fmt.Println("CNAME Record: None Found")
		} else {
			fmt.Println("CNAME Record:", profile.CNAME)
		}
	}
}

func PrintLine(label string, items []string) {
	if len(items) == 0 {
		fmt.Println("None Found")
		return
	}
	fmt.Println(label, strings.Join(items, ", "))
}

func ToString[T any](items []T, format func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, format(item))
	}
	return out
}

func CheckUptime(domain string) {
	status, duration, err := checkURL("https://" + domain)
	if err != nil {
		fmt.Println("DOWN:", err)
		return
	}
	if isDown(status) {
		fmt.Println("DOWN:", status)
		return
	}

	fmt.Println("UP:", status, duration)
}

func checkURL(url string) (int, time.Duration, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	start := time.Now()

	resp, err := client.Get(url)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	elapsed := time.Since(start)

	return resp.StatusCode, elapsed, nil
}

func isDown(status int) bool {
	return status >= 500
}
