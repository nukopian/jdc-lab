package main

import "testing"

func TestLocal(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:8060": true, "localhost:8060": true, "[::1]:8060": true, "127.0.0.2:80": true,
		":8060": false, "0.0.0.0:8060": false, "192.168.1.20:8060": false, "example.com:80": false, "8060": false,
	} {
		if err := local(addr); (err == nil) != ok {
			t.Errorf("local(%q) = %v, want ok %v", addr, err, ok)
		}
	}
}
