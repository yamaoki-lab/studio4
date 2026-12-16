package main

import (
	"io"
	"log"
	"net"
	"slices"
	"testing"
)

func TestListeningURLs(t *testing.T) {
	address := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 49152}
	got := listeningURLs(address, log.New(io.Discard, "", 0))
	want := []string{"http://localhost:49152/", "http://127.0.0.1:49152/"}
	if !slices.Equal(got, want) {
		t.Fatalf("待受 URL 一覧 = %v, want %v", got, want)
	}
}

func TestListeningURLsOnAllInterfaces(t *testing.T) {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, address := range addresses {
		if ip := address.(*net.IPNet).IP; ip.To4() != nil && !ip.IsLoopback() {
			want = append(want, "http://"+ip.String()+":49152/")
		}
	}
	if len(want) == 0 {
		t.Skip("このマシンには他のマシンから到達可能な IPv4 アドレスがありません")
	}
	slices.Sort(want)
	want = append([]string{"http://localhost:49152/"}, slices.Compact(want)...)

	for _, ip := range []net.IP{net.IPv4zero, net.IPv6unspecified} {
		got := listeningURLs(&net.TCPAddr{IP: ip, Port: 49152}, log.New(io.Discard, "", 0))
		if !slices.Equal(got, want) {
			t.Errorf("%s の待受 URL 一覧 = %v, want %v", ip, got, want)
		}
	}
}
