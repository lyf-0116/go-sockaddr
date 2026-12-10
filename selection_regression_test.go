// Copyright IBM Corp. 2016, 2026
// SPDX-License-Identifier: MPL-2.0

package sockaddr_test

import (
	"net"
	"reflect"
	"testing"

	sockaddr "github.com/hashicorp/go-sockaddr"
)

func TestMultiSegmentSelectorsUseSetSemantics(t *testing.T) {
	ifAddrs := sockaddr.IfAddrs{
		{SockAddr: sockaddr.MustIPv4Addr("192.168.1.10/24")},
		{SockAddr: sockaddr.MustIPv4Addr("10.1.2.3/8")},
		{SockAddr: sockaddr.MustIPv4Addr("8.8.8.8/32")},
		{SockAddr: sockaddr.MustIPv6Addr("2406:7400:63:ef5::1/128")},
	}

	matched, remainder, err := sockaddr.IfByRFCs("1918|6890", ifAddrs)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(matched), 2; got != want {
		t.Fatalf("matched RFC addresses: got %d, want %d", got, want)
	}
	if got, want := len(remainder), 2; got != want {
		t.Fatalf("remaining RFC addresses: got %d, want %d", got, want)
	}
	if remainder[0].SockAddr.String() != "8.8.8.8" {
		t.Fatalf("unexpected remaining RFC address: %s", remainder[0].SockAddr)
	}

	matched, remainder, err = sockaddr.IfByNetwork("10.0.0.0/8|10.1.0.0/16", ifAddrs)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(matched), 1; got != want {
		t.Fatalf("matched network addresses: got %d, want %d", got, want)
	}
	if got, want := len(remainder), 3; got != want {
		t.Fatalf("remaining network addresses: got %d, want %d", got, want)
	}

	matched, remainder, err = sockaddr.IfByType("IPv4|IP", ifAddrs)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(matched), 4; got != want {
		t.Fatalf("matched types: got %d, want %d", got, want)
	}
	if got, want := len(remainder), 0; got != want {
		t.Fatalf("remaining types: got %d, want %d", got, want)
	}

	matched, remainder, err = sockaddr.IfByType("IPv4|UNIX", ifAddrs)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(matched), 3; got != want {
		t.Fatalf("matched types: got %d, want %d", got, want)
	}
	if got, want := len(remainder), 1; got != want {
		t.Fatalf("remaining types: got %d, want %d", got, want)
	}
}

func TestExcludeMultiSegmentRemovesUnion(t *testing.T) {
	ifAddrs := sockaddr.IfAddrs{
		{SockAddr: sockaddr.MustIPv4Addr("192.168.1.10/24")},
		{SockAddr: sockaddr.MustIPv4Addr("10.1.2.3/8")},
		{SockAddr: sockaddr.MustIPv4Addr("8.8.8.8/32")},
	}

	kept, err := sockaddr.ExcludeIfs("rfc", "1918|6890", ifAddrs)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(kept), 1; got != want {
		t.Fatalf("kept addresses: got %d, want %d", got, want)
	}
	if kept[0].SockAddr.String() != "8.8.8.8" {
		t.Fatalf("unexpected kept address: %s", kept[0].SockAddr)
	}
}

func TestUniqueIfAddrsByRemovesNonAdjacentDuplicates(t *testing.T) {
	ifAddrs := sockaddr.IfAddrs{
		{
			SockAddr:  sockaddr.MustIPv4Addr("192.168.1.10/24"),
			Interface: net.Interface{Name: "eth0"},
		},
		{
			SockAddr:  sockaddr.MustIPv4Addr("10.0.0.1/8"),
			Interface: net.Interface{Name: "eth1"},
		},
		{
			SockAddr:  sockaddr.MustIPv4Addr("192.168.1.10/24"),
			Interface: net.Interface{Name: "eth2"},
		},
	}

	unique, err := sockaddr.UniqueIfAddrsBy("address", ifAddrs)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(unique), 2; got != want {
		t.Fatalf("unique addresses: got %d, want %d", got, want)
	}
}

func TestSortIfByIsStableAcrossCollectionOrder(t *testing.T) {
	snapshot := sockaddr.IfAddrs{
		{
			SockAddr:  sockaddr.MustIPv4Addr("192.168.1.11/24"),
			Interface: net.Interface{Index: 2, Name: "eth0"},
		},
		{
			SockAddr:  sockaddr.MustIPv4Addr("192.168.1.10/24"),
			Interface: net.Interface{Index: 1, Name: "eth1"},
		},
		{
			SockAddr:  sockaddr.MustIPv6Addr("fe80::1/64"),
			Interface: net.Interface{Index: 3, Name: "eth2"},
		},
		{
			SockAddr:  sockaddr.MustIPv6Addr("2001:4860::1/128"),
			Interface: net.Interface{Index: 4, Name: "eth3"},
		},
	}

	reversed := make(sockaddr.IfAddrs, 0, len(snapshot))
	for i := len(snapshot) - 1; i >= 0; i-- {
		reversed = append(reversed, snapshot[i])
	}

	first, err := sockaddr.SortIfBy("type", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	second, err := sockaddr.SortIfBy("type", reversed)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Fatalf("sort order changed for the same snapshot:\nfirst:  %v\nsecond: %v", first, second)
	}

	first, err = sockaddr.SortIfBy("private", snapshot)
	if err != nil {
		t.Fatal(err)
	}
	second, err = sockaddr.SortIfBy("private", reversed)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("private sort order changed for the same snapshot:\nfirst:  %v\nsecond: %v", first, second)
	}
}

func TestGetInterfaceIPErrorsOnEmptyCandidateSet(t *testing.T) {
	if _, err := sockaddr.GetInterfaceIP("^no-such-interface$"); err == nil {
		t.Fatal("expected an error for an empty interface candidate set")
	}

	if _, err := sockaddr.GetInterfaceIPs("^no-such-interface$"); err == nil {
		t.Fatal("expected an error for an empty interface candidate set")
	}
}
