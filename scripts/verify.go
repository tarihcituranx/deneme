package main

import (
	"fmt"
	router "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
	"maps"
	"os"
	"regexp"
	"strings"
)

func read(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return b
}
func main() {
	want, got := map[string]bool{}, map[string]bool{}
	for _, s := range strings.Split(string(read(os.Args[1])), "\n") {
		s = strings.TrimSpace(strings.SplitN(s, "#", 2)[0])
		if s == "" {
			continue
		}
		if !strings.Contains(s, ":") {
			s = "domain:" + s
		}
		want[s] = true
	}
	var list router.GeoSiteList
	if err := proto.Unmarshal(read(os.Args[2]), &list); err != nil {
		panic(err)
	}
	tr := 0
	for _, site := range list.Entry {
		if site.CountryCode != "TR" {
			continue
		}
		tr++
		for _, d := range site.Domain {
			prefix := map[router.Domain_Type]string{router.Domain_RootDomain: "domain:", router.Domain_Regex: "regexp:", router.Domain_Full: "full:", router.Domain_Plain: "keyword:"}[d.Type]
			if d.Type == router.Domain_Regex {
				regexp.MustCompile(d.Value)
			}
			got[prefix+d.Value] = true
		}
	}
	if tr != 1 || len(want) == 0 || !maps.Equal(want, got) {
		panic("TR list mismatch")
	}
	fmt.Printf("TR verified: %d unique rules, %d categories\n", len(got), len(list.Entry))
}
