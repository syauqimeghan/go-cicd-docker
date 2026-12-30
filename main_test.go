package main

import "testing"

func TestGetMessage(t *testing.T) {
	expected := "Hello! CI/CD Golang dengan GitHub Actions, Docker, dan Docker Hub berhasil!"
	actual := getMessage()
	if actual != expected {
		t.Errorf("Hasil diharapkan %q, tetapi mendapat %q", expected, actual)
	}
}