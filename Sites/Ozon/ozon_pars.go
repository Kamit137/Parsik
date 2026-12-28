package Ozon

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

type Price struct {
	Price string
	Date  string
}
type Product struct {
	Name  string
	Price []Price
	Img   string
}

func Fetch(ctx context.Context, raw string) (Product, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "python3", "Sites/Ozon/ozon_parser.py", raw).Output()
	if err != nil {
		return Product{}, err
	}
	var product Product
	if err := json.Unmarshal(out, &product); err != nil {
		return Product{}, err
	}
	if product.Name == "" {
		return Product{}, fmt.Errorf("missing product name")
	}
	return product, nil
}
