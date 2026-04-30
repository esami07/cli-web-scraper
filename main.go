package main

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fatih/color"
	figlet "github.com/mbndr/figlet4go"
)


type Haber struct {
	Baslik   string
	Aciklama string
	Tarih    string
}


type RSS struct {
	Kanal Kanal `xml:"channel"`
}

type Kanal struct {
	Ogeler []Oge `xml:"item"`
}

type Oge struct {
	Baslik      string `xml:"title"`
	Aciklama    string `xml:"description"`
	YayinTarihi string `xml:"pubDate"`
}

func main() {
	
	siteler := map[string]struct {
		SiteAdi string
		URL     string
	}{
		"1": {
			SiteAdi: "thehackernews",
			URL:     "https://feeds.feedburner.com/TheHackersNews?format=xml",
		},
		"2": {
			SiteAdi: "usom",
			URL:     "https://www.usom.gov.tr/rss/tehdit.rss",
		},
		"3": {
			SiteAdi: "hackernews",
			URL:     "https://news.ycombinator.com/rss",
		},
	}

	
	argumanlar := os.Args[1:]

	
	if len(argumanlar) == 0 {
		bannerYazdir()
		kullanimKilavuzunuGoster()
		return
	}

	secim := argumanlar[0]
	site, bulunduMu := siteler[secim]

	if !bulunduMu {
		color.Red("Hata: Gecersiz secim '%s'. Lutfen 1, 2 veya 3 kullanin.", secim)
		return
	}

	
	tarihGizle, aciklamaGizle := filtreKontrol(argumanlar[1:])

	color.Yellow("\n[%s] verileri cekiliyor...\n", strings.ToUpper(site.SiteAdi))

	
	haberListesi, hata := rssVerisiniCek(site.URL)
	if hata != nil {
		color.Red("Hata olustu: %v", hata)
		return
	}

	
	haberleriYazdir(haberListesi, tarihGizle, aciklamaGizle)
	hata = dosyayaKaydet(site.SiteAdi, haberListesi, tarihGizle, aciklamaGizle)
	if hata != nil {
		color.Red("Dosya kayit hatasi: %v", hata)
	}
}



func bannerYazdir() {
	ascii := figlet.NewAsciiRender()
	renderYazi, _ := ascii.Render("YAVUZLAR")
	color.Cyan(renderYazi)
	color.Yellow("CLI WEB SCRAPER TOOL v2.0")
	fmt.Println()
}

func kullanimKilavuzunuGoster() {
	color.Green("Kullanim Şekli:")
	fmt.Println("  go run main.go [site_no] [parametreler]")
	fmt.Println("\nSite Numaralari:")
	fmt.Println("  1 - The Hacker News")
	fmt.Println("  2 - USOM")
	fmt.Println("  3 - Hacker News")
	fmt.Println("\nParametreler:")
	fmt.Println("  -date         : Tarih bilgisini gizler")
	fmt.Println("  -description  : Aciklama bilgisini gizler")
	fmt.Println("\nOrnek:")
	color.White("  go run main.go 1 -date")
}

func rssVerisiniCek(url string) ([]Haber, error) {
	istemci := &http.Client{Timeout: 15 * time.Second}
	istek, hata := http.NewRequest("GET", url, nil)
	if hata != nil {
		return nil, hata
	}

	istek.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) GoScraper/2.0")

	yanit, hata := istemci.Do(istek)
	if hata != nil {
		return nil, hata
	}
	defer yanit.Body.Close()

	var rss RSS
	hata = xml.NewDecoder(yanit.Body).Decode(&rss)
	if hata != nil {
		return nil, hata
	}

	var haberListesi []Haber
	for _, oge := range rss.Kanal.Ogeler {
		haberListesi = append(haberListesi, Haber{
			Baslik:   metniTemizle(oge.Baslik),
			Aciklama: metniTemizle(oge.Aciklama),
			Tarih:    metniTemizle(oge.YayinTarihi),
		})
	}
	return haberListesi, nil
}

func haberleriYazdir(haberListesi []Haber, tarihGizle bool, aciklamaGizle bool) {
	for i, haber := range haberListesi {
		color.Blue("%d. Haber", i+1)
		color.Cyan("Baslik: %s", haber.Baslik)
		if !aciklamaGizle {
			fmt.Printf("Aciklama: %s\n", haber.Aciklama)
		}
		if !tarihGizle {
			color.Magenta("Tarih: %s", haber.Tarih)
		}
		fmt.Println("------------------------------------------------------------")
	}
}

func dosyayaKaydet(siteAdi string, haberListesi []Haber, tarihGizle bool, aciklamaGizle bool) error {
	_ = os.MkdirAll("output", os.ModePerm)
	dosyaYolu := filepath.Join("output", fmt.Sprintf("%s_%s.txt", siteAdi, time.Now().Format("2006-01-02_15-04-05")))
	
	dosya, hata := os.Create(dosyaYolu)
	if hata != nil {
		return hata
	}
	defer dosya.Close()

	yazici := bufio.NewWriter(dosya)
	for i, haber := range haberListesi {
		fmt.Fprintf(yazici, "%d. Haber\nBaslik: %s\n", i+1, haber.Baslik)
		if !aciklamaGizle {
			fmt.Fprintf(yazici, "Aciklama: %s\n", haber.Aciklama)
		}
		if !tarihGizle {
			fmt.Fprintf(yazici, "Tarih: %s\n", haber.Tarih)
		}
		fmt.Fprintln(yazici, "------------------------------------------------------------")
	}
	yazici.Flush()
	color.Green("\n[Basarili] Veriler kaydedildi: %s", dosyaYolu)
	return nil
}

func filtreKontrol(parcalar []string) (bool, bool) {
	tarih := false
	desc := false
	for _, p := range parcalar {
		if p == "-date" {
			tarih = true
		}
		if p == "-description" {
			desc = true
		}
	}
	return tarih, desc
}

func metniTemizle(metin string) string {
	metin = strings.ReplaceAll(metin, "\n", " ")
	return strings.Join(strings.Fields(metin), " ")
}