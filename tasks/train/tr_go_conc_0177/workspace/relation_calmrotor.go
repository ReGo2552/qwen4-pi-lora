package calmrotor

func match(a, b, k, n int) bool { req := (a << (k % 4)) & 15; return b&req == 0 && pop(b&^req) == n%4 }
