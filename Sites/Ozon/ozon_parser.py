"""Read a product page and emit a single JSON document for the Go adapter."""
import datetime
import json
import re
import sys


def parse_product(soup):
    title = soup.select_one('[data-widget="webProductHeading"] h1')
    price_block = soup.select_one('[data-widget="webPrice"]')
    if not title or not price_block:
        raise ValueError("Missing product title or price")
    price = re.search(r"(\d[\d\s]*)\s*₽", price_block.get_text(" ", strip=True))
    if not price:
        raise ValueError("Missing numeric price")
    image = soup.select_one('div[data-widget="webGallery"] img, img.zoom-image')
    return {
        "Name": title.get_text(" ", strip=True),
        "Price": [{
            "Price": "".join(price.group(1).split()),
            "Date": datetime.date.today().isoformat(),
        }],
        "Img": image.get("src", "") if image else "",
    }


def main(url):
    from bs4 import BeautifulSoup
    from selenium import webdriver
    from selenium.webdriver.common.by import By
    from selenium.webdriver.support import expected_conditions as conditions
    from selenium.webdriver.support.ui import WebDriverWait

    with webdriver.Chrome() as driver:
        driver.set_page_load_timeout(20)
        driver.get(url)
        WebDriverWait(driver, 10).until(conditions.presence_of_element_located(
            (By.CSS_SELECTOR, '[data-widget="webPrice"]')
        ))
        product = parse_product(BeautifulSoup(driver.page_source, "html.parser"))
        print(json.dumps(product, ensure_ascii=False))


if __name__ == "__main__":
    main(sys.argv[1])
