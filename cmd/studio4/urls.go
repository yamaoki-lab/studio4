package main

import (
	"log"
	"net"
	"net/url"
	"slices"
	"strconv"
)

func listeningURLs(address *net.TCPAddr, logger *log.Logger) []string {
	hosts := []string{address.IP.String()}
	switch {
	case address.IP.IsUnspecified():
		hosts = []string{"localhost"}
		addresses, err := net.InterfaceAddrs()
		if err != nil {
			logger.Printf("ローカルの IPv4 アドレスの取得に失敗しました: %v", err)
		}
		for _, address := range addresses {
			ip, _, err := net.ParseCIDR(address.String())
			if err == nil && ip.To4() != nil && !ip.IsLoopback() {
				hosts = append(hosts, ip.String())
			}
		}
		slices.Sort(hosts[1:])
		hosts = slices.Compact(hosts)
	case address.IP.Equal(net.IPv4(127, 0, 0, 1)), address.IP.Equal(net.IPv6loopback):
		hosts = append([]string{"localhost"}, hosts...)
	}
	if address.Zone != "" {
		hosts[len(hosts)-1] += "%" + address.Zone
	}

	port := strconv.Itoa(address.Port)
	urls := make([]string, 0, len(hosts))
	for _, host := range hosts {
		target := url.URL{Scheme: "http", Host: net.JoinHostPort(host, port), Path: "/"}
		urls = append(urls, target.String())
	}
	return urls
}
