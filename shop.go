package main

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	storefrontui "github.com/SORNISITH/storefront-ui"
	"github.com/gin-gonic/gin"
)

// item [Private]: a product of the demo with its drawing.
type item struct {
	slug, name, category string
	cents, was, stock    int64
	text, color, drawing string
}

var items = []item{
	{"desk-lamp", "Desk lamp", "light", 2900, 3900, 12, "A small lamp for reading and work.", "#e8eef5", "M150 300h100M200 300V180l-60-70M110 130l60-50 40 60z"},
	{"floor-lamp", "Floor lamp", "light", 7900, 0, 5, "Warm light for a corner of the room.", "#f3ece2", "M150 330h100M200 330V130M150 130h100l-25-60h-50z"},
	{"oak-chair", "Oak chair", "sit", 8900, 0, 8, "A strong chair made of oak.", "#ecefe6", "M140 70v260M140 200h120v130M140 80h20v110M140 260h120"},
	{"stool", "Stool", "sit", 3900, 4900, 0, "Light enough to carry with one hand.", "#f1e9ee", "M130 170h140v25H130zM150 195l-20 135M250 195l20 135M140 270h120"},
	{"round-table", "Round table", "table", 14900, 0, 3, "For four people.", "#e6efee", "M90 150c0-40 220-40 220 0s-220 40-220 0M200 180v130M140 330l60-25 60 25"},
	{"shelf", "Shelf", "table", 6900, 8900, 9, "Three boards for books and plants.", "#eee9e2", "M110 70v260M290 70v260M110 120h180M110 210h180M110 300h180M140 120V85h20v35M170 210v-45h20v45"},
	{"clock", "Wall clock", "light", 2400, 0, 20, "It makes no noise.", "#e7ebf2", "M200 100a100 100 0 1 0 .1 0M200 140v60l40 25"},
	{"plant", "Green plant", "table", 1900, 0, 30, "Needs water once a week.", "#e6f0e6", "M150 260h100l-12 70h-76zM200 260v-90M200 200c-60 0-70-40-70-70 50 0 70 30 70 70M200 170c0-50 30-70 80-70 0 50-30 70-80 70"},
}

// shop [Private]: the settings of the example shop.
func shop(router gin.IRouter, base string) storefrontui.Config {
	card := func(p item) storefrontui.Product {
		return storefrontui.Product{Slug: p.slug, Name: p.name, Image: base + "/img/" + p.slug + ".svg", Cents: p.cents, Was: p.was, Stock: p.stock}
	}
	return storefrontui.Config{
		Router: router, Title: "Demo Shop", Theme: "light", Links: []storefrontui.Link{{Name: "About this demo", URL: base + "/start"}},
		Categories: func(context.Context) ([]storefrontui.Category, error) {
			return []storefrontui.Category{{Slug: "light", Name: "Lamps and clocks"}, {Slug: "sit", Name: "Chairs"}, {Slug: "table", Name: "Tables and more"}}, nil
		},
		Products: func(_ context.Context, q storefrontui.Query) ([]storefrontui.Product, string, error) {
			list := []storefrontui.Product{}
			for _, p := range items {
				if q.Category != "" && q.Category != p.category || !strings.Contains(strings.ToLower(p.name+" "+p.text), strings.ToLower(q.Search)) ||
					q.InStock && p.stock == 0 || q.Sale && p.was == 0 || p.cents < q.Min || q.Max > 0 && p.cents > q.Max {
					continue
				}
				list = append(list, card(p))
			}
			if q.Popular {
				slices.Reverse(list)
			}
			slices.SortStableFunc(list, func(a, b storefrontui.Product) int {
				return map[string]int{"cheap": 1, "dear": -1}[q.Sort] * int(a.Cents-b.Cents)
			})
			return list[:min(len(list), max(q.Limit, 1))], "", nil
		},
		Product: func(_ context.Context, slug string) (*storefrontui.Detail, error) {
			i := slices.IndexFunc(items, func(p item) bool { return p.slug == slug })
			if i < 0 {
				return nil, nil
			}
			p := items[i]
			return &storefrontui.Detail{Product: card(p), ID: p.slug, Description: p.text, Images: []string{card(p).Image}, Category: p.category,
				Variants: []storefrontui.Variant{{ID: p.slug, Name: p.name, Cents: p.cents, Was: p.was, Stock: p.stock}}}, nil
		},
	}
}

// handleImage [Route]: GET /img/:file
func handleImage(c *gin.Context) {
	for _, p := range items {
		if p.slug+".svg" == c.Param("file") {
			c.Data(http.StatusOK, "image/svg+xml", fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 400"><path fill="%s" d="M0 0h400v400H0z"/><path fill="none" stroke="#1f2d3d" stroke-width="7" stroke-linejoin="round" stroke-linecap="round" d="%s"/></svg>`, p.color, p.drawing))
			return
		}
	}
	c.Status(http.StatusNotFound)
}
