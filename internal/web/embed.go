package web

import "embed"

//go:embed static/* static/vendor/*
var StaticFS embed.FS
