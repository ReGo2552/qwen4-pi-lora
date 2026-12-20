package badgeconsensus

import (
	"testing"
)

func TestOldBadgeSlipCannotWithdrawNext(t *testing.T) {
	var reg Registrar
	_, first := reg.Register(5)
	next := make(chan func() bool, 1)
	go func() { _, closeNew := reg.Register(5); next <- closeNew }()
	release := <-next
	if first() {
		t.Fatal("old registrar canceled the new badge")
	}
	if !release() || release() {
		t.Fatal("new slip was not single use")
	}
}
