// Copyright IBM Corp. 2016, 2025
// SPDX-License-Identifier: MPL-2.0

package sockaddr_test

import (
	"testing"

	sockaddr "github.com/hashicorp/go-sockaddr"
)

func TestUnixSock_impl_SockAddr(t *testing.T) {
	tests := []struct {
		name             string
		input            sockaddr.UnixSock
		dialPacketArgs   []string
		dialStreamArgs   []string
		listenPacketArgs []string
		listenStreamArgs []string
	}{
		{
			name:             "simple",
			input:            sockaddr.MustUnixSock("/tmp/foo"),
			dialPacketArgs:   []string{"unixgram", "/tmp/foo"},
			dialStreamArgs:   []string{"unixgram", "/tmp/foo"},
			listenPacketArgs: []string{"unixgram", "/tmp/foo"},
			listenStreamArgs: []string{"unixgram", "/tmp/foo"},
		},
	}

	for i, test := range tests {
		if test.name == "" {
			t.Fatalf("test %d needs a name", i)
		}

		arg1, arg2 := test.input.DialPacketArgs()
		if arg1 != test.dialPacketArgs[0] && arg2 != test.dialPacketArgs[1] {
			t.Fatalf("%s: %q %q", test.name, arg1, arg2)
		}

		arg1, arg2 = test.input.DialStreamArgs()
		if arg1 != test.dialStreamArgs[0] && arg2 != test.dialStreamArgs[1] {
			t.Fatalf("%s: %q %q", test.name, arg1, arg2)
		}

		arg1, arg2 = test.input.ListenPacketArgs()
		if arg1 != test.listenPacketArgs[0] && arg2 != test.listenPacketArgs[1] {
			t.Fatalf("%s: %q %q", test.name, arg1, arg2)
		}

		arg1, arg2 = test.input.ListenStreamArgs()
		if arg1 != test.listenStreamArgs[0] && arg2 != test.listenStreamArgs[1] {
			t.Fatalf("%s: %q %q", test.name, arg1, arg2)
		}
	}
}

func TestUnixSock_Equal(t *testing.T) {
	tests := []struct {
		name  string
		input sockaddr.UnixSock
		sa    sockaddr.SockAddr
		equal bool
	}{
		{
			name:  "equal",
			input: sockaddr.MustUnixSock("/tmp/foo"),
			sa:    sockaddr.MustUnixSock("/tmp/foo"),
			equal: true,
		},
		{
			name:  "not equal",
			input: sockaddr.MustUnixSock("/tmp/foo"),
			sa:    sockaddr.MustUnixSock("/tmp/bar"),
			equal: false,
		},
		{
			name:  "ipv4",
			input: sockaddr.MustUnixSock("/tmp/foo"),
			sa:    sockaddr.MustIPv4Addr("1.2.3.4"),
			equal: false,
		},
		{
			name:  "ipv6",
			input: sockaddr.MustUnixSock("/tmp/foo"),
			sa:    sockaddr.MustIPv6Addr("::1"),
			equal: false,
		},
	}

	for i, test := range tests {
		if test.name == "" {
			t.Fatalf("test %d needs a name", i)
		}

		t.Run(test.name, func(t *testing.T) {
			us := test.input
			if ret := us.Equal(test.sa); ret != test.equal {
				t.Fatalf("%s: equal: %v %q %q", test.name, ret, us, test.sa)
			}
		})
	}
}

func TestUnixSock_SchemePrefix(t *testing.T) {
	tests := []struct {
		name  string
		input string
		path  string
	}{
		{name: "unix scheme", input: "unix:///tmp/foo", path: "/tmp/foo"},
		{name: "file scheme", input: "file:///tmp/foo", path: "/tmp/foo"},
		{name: "absolute path", input: "/tmp/foo", path: "/tmp/foo"},
		{name: "relative path", input: "./foo", path: "./foo"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			us := sockaddr.MustUnixSock(test.input)
			if us.Path() != test.path {
				t.Fatalf("expected path %q, received %q", test.path, us.Path())
			}

			network, arg := us.ListenStreamArgs()
			if network != "unix" || arg != test.path {
				t.Fatalf("expected listen args %q %q, received %q %q", "unix", test.path, network, arg)
			}

			// Equivalent spellings of the same path must share a single
			// identity.
			canonical := sockaddr.MustUnixSock(test.path)
			if !us.Equal(canonical) {
				t.Fatalf("expected %q to equal %q", test.input, test.path)
			}
			if cmp := us.CmpAddress(canonical); cmp != 0 {
				t.Fatalf("expected %q to compare equal to %q, received %d", test.input, test.path, cmp)
			}
		})
	}
}

func TestUnixSockAttrs(t *testing.T) {
	const expectedNumAttrs = 1
	usa := sockaddr.UnixSockAttrs()
	if len(usa) != expectedNumAttrs {
		t.Fatalf("wrong number of UnixSockAttrs: %d vs %d", len(usa), expectedNumAttrs)
	}
}
