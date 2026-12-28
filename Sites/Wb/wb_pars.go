package wb_pars

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	Ozon "Parsik/Sites/Ozon"
	"strconv"
	"strings"
	"time"
)

// ------------------------------------------------------------------
type JSON struct {
	Data Data `json:"data"`
}
type Data struct {
	Products []Product `json:"products"`
}
type Product struct {
	Name       string `json:"name"`
	SalePriceU int    `json:"salePriceU"`
}

//-----------------------------------------------------

func Fetch(ctx context.Context, productURL string) (Ozon.Product, error) {
	id, err := productID(productURL)
	if err != nil {
		return Ozon.Product{}, err
	}
	endpoint := "https://card.wb.ru/cards/detail?appType=1&curr=rub&dest=-1257786&spp=27&nm=" + strconv.Itoa(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Ozon.Product{}, err
	}
	client := http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return Ozon.Product{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Ozon.Product{}, fmt.Errorf("catalog: %s", res.Status)
	}
	return decodeCard(io.LimitReader(res.Body, 2<<20), id)
}
func decodeCard(r io.Reader, id int) (Ozon.Product, error) {
	var response JSON
	if err := json.NewDecoder(r).Decode(&response); err != nil {
		return Ozon.Product{}, err
	}
	if len(response.Data.Products) == 0 {
		return Ozon.Product{}, fmt.Errorf("product unavailable")
	}
	item := response.Data.Products[0]
	price := fmt.Sprintf("%.2f", float64(item.SalePriceU)/100)
	return Ozon.Product{Name: item.Name, Price: []Ozon.Price{{Price: price, Date: time.Now().Format("02.01.2006")}}, Img: imageURL(id)}, nil
}
func productID(raw string) (int, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return 0, err
	}
	value := u.Query().Get("nm")
	if value == "" {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) >= 2 && parts[0] == "catalog" {
			value = parts[1]
		}
	}
	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid product ID")
	}
	return id, nil
}
func imageURL(artI int) string {
	art := strconv.Itoa(artI)
	short_art := artI / 100000
	short_art2 := artI / 1000

	string_short_art := strconv.Itoa(short_art)

	string_short_art2 := strconv.Itoa(short_art2)
	basket := ""
	switch {
	case 0 <= short_art && short_art <= 143:
		basket = "01"
	case 144 <= short_art && short_art <= 287:
		basket = "02"
	case 288 <= short_art && short_art <= 431:
		basket = "03"
	case 432 <= short_art && short_art <= 719:
		basket = "04"
	case 720 <= short_art && short_art <= 1007:
		basket = "05"
	case 1008 <= short_art && short_art <= 1061:
		basket = "06"
	case 1062 <= short_art && short_art <= 1115:
		basket = "07"
	case 1116 <= short_art && short_art <= 1169:
		basket = "08"
	case 1170 <= short_art && short_art <= 1313:
		basket = "09"
	case 1314 <= short_art && short_art <= 1601:
		basket = "10"
	case 1602 <= short_art && short_art <= 1655:
		basket = "11"
	case 1656 <= short_art && short_art <= 1919:
		basket = "12"
	case 1920 <= short_art && short_art <= 2045:
		basket = "13"
	case 2046 <= short_art && short_art <= 2189:
		basket = "14"
	case 2190 <= short_art && short_art <= 2405:
		basket = "15"
	default:
		basket = "16"
	}
	img := fmt.Sprintf("https://basket-%s.wb.ru/vol%s/part%s/%s/images/big/1.webp", basket, string_short_art, string_short_art2, art)

	return img
}
