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
	Baslik   string `xml:"title"`
	Aciklama string `xml:"description"`
	YayinTarihi string `xml:"pubDate"`
}

func bannerYazdir() {
	ascii := figlet.NewAsciiRender()

	renderYazi, hata := ascii.Render("YAVUZLAR")
	if hata != nil {
		fmt.Println("Yazi olusturulamadi.")
		return
	}

	color.Cyan(renderYazi)
	color.Yellow("CLI WEB SCRAPER TOOL")
	fmt.Println()
}

func menuyuGoster() {
	bannerYazdir()

	color.Green("===================================")
	color.Green("Kullanim:")
	color.White("  -1              The Hacker News verilerini cek")
	color.White("  -2              USOM verilerini cek")
	color.White("  -3              Hacker News verilerini cek")
	color.White("  -4              cikis")
	color.White("  -date           tarih bilgisini gizle")
	color.White("  -description    aciklama bilgisini gizle")
	fmt.Println()

	color.Green("Ornekler:")
	color.White("  -1")
	color.White("  -2 -date")
	color.White("  -3 -description")
	color.White("  -1 -date -description")
	color.Green("===================================")
	fmt.Print("Seciminizi girin: ")
}

func metniTemizle(metin string) string {
	metin = strings.ReplaceAll(metin, "\n", " ")
	metin = strings.ReplaceAll(metin, "\r", " ")
	metin = strings.ReplaceAll(metin, "\t", " ")
	metin = strings.TrimSpace(metin)

	alanlar := strings.Fields(metin)
	return strings.Join(alanlar, " ")
}

func rssVerisiniCek(url string) ([]Haber, error) {//verilen urlden rss verisini çekip lsitesine donusturduk..
	istemci := &http.Client{
		Timeout: 15 * time.Second,
	}

	istek, hata := http.NewRequest("GET", url, nil)
	if hata != nil {
		return nil, hata
	}

	istek.Header.Set("User-Agent", "Mozilla/5.0 (compatible; GoScraper/1.0)")
	istek.Header.Set("Accept", "application/rss+xml, application/xml, text/xml;q=0.9, */*;q=0.8")

	yanit, hata := istemci.Do(istek)
	if hata != nil {
		return nil, hata
	}
	defer yanit.Body.Close()

	if yanit.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("istek basarisiz oldu, status code: %d", yanit.StatusCode)
	}

	var rss RSS
	hata = xml.NewDecoder(yanit.Body).Decode(&rss)
	if hata != nil {
		return nil, hata
	}

	var haberListesi []Haber

	for _, oge := range rss.Kanal.Ogeler {
		haber := Haber{
			Baslik:   metniTemizle(oge.Baslik),
			Aciklama: metniTemizle(oge.Aciklama),
			Tarih:    metniTemizle(oge.YayinTarihi),
		}
		haberListesi = append(haberListesi, haber)
	}

	return haberListesi, nil
}

func haberleriYazdir(haberListesi []Haber, tarihGizle bool, aciklamaGizle bool) {
	if len(haberListesi) == 0 {
		color.Red("Hic veri bulunamadi.")
		return
	}

	for i, haber := range haberListesi {
		color.Blue("%d. Haber", i+1)
		color.Cyan("Baslik: %s", haber.Baslik)

		if !aciklamaGizle {
			color.White("Aciklama: %s", haber.Aciklama)
		}

		if !tarihGizle {
			color.Magenta("Tarih: %s", haber.Tarih)
		}

		color.Green("------------------------------------------------------------")
	}
}

func dosyayaKaydet(siteAdi string, haberListesi []Haber, tarihGizle bool, aciklamaGizle bool) error {
	hata := os.MkdirAll("output", os.ModePerm)
	if hata != nil {
		return hata
	}

	zamanDamgasi := time.Now().Format("2006-01-02_15-04-05")
	dosyaAdi := fmt.Sprintf("%s_%s.txt", siteAdi, zamanDamgasi)
	dosyaYolu := filepath.Join("output", dosyaAdi)

	dosya, hata := os.Create(dosyaYolu)//kyıt için txt dosyası oluşturduk
	if hata != nil {
		return hata
	}
	defer dosya.Close()

	for i, haber := range haberListesi {
		_, _ = fmt.Fprintf(dosya, "%d. Haber\n", i+1)
		_, _ = fmt.Fprintf(dosya, "Baslik: %s\n", haber.Baslik)

		if !aciklamaGizle {
			_, _ = fmt.Fprintf(dosya, "Aciklama: %s\n", haber.Aciklama)
		}

		if !tarihGizle {
			_, _ = fmt.Fprintf(dosya, "Tarih: %s\n", haber.Tarih)
		}

		_, _ = fmt.Fprintln(dosya, "------------------------------------------------------------")
	}

	color.Green("\nVeriler dosyaya kaydedildi: %s", dosyaYolu)
	return nil
}

func filtreKontrol(parcalar []string) (bool, bool) {
	tarihGizle := false
	aciklamaGizle := false

	for _, parca := range parcalar {
		if parca == "-date" {
			tarihGizle = true
		}
		if parca == "-description" {
			aciklamaGizle = true
		}
	}

	return tarihGizle, aciklamaGizle
}

func main() {
	siteler := map[string]struct {
		SiteAdi string
		URL     string
	}{
		"-1": {
			SiteAdi: "thehackernews",
			URL:     "https://feeds.feedburner.com/TheHackersNews?format=xml",
		},
		"-2": {
			SiteAdi: "usom",
			URL:     "https://www.usom.gov.tr/rss/tehdit.rss",
		},
		"-3": {
			SiteAdi: "hackernews",
			URL:     "https://news.ycombinator.com/rss",
		},
	}

	okuyucu := bufio.NewReader(os.Stdin)

	for {
		menuyuGoster()

		giris, hata := okuyucu.ReadString('\n')
		if hata != nil {
			color.Red("Giris okunurken hata olustu: %v", hata)
			continue
		}

		giris = strings.TrimSpace(giris)

		if giris == "" {
			color.Red("Lutfen bir secim gir.")
			continue
		}

		parcalar := strings.Fields(giris)
		secim := parcalar[0]

		if secim == "-4" {
			color.Red("Programdan cikiliyor...")
			break
		}

		site, bulunduMu := siteler[secim]
		if !bulunduMu {
			color.Red("Gecersiz secim yaptin.")
			continue
		}

		tarihGizle, aciklamaGizle := filtreKontrol(parcalar[1:])

		color.Yellow("\n%s verileri cekiliyor...\n", site.SiteAdi)

		haberListesi, hata := rssVerisiniCek(site.URL)//burda da mevcut sitenin rss verisni çekiyorz
		if hata != nil {
			color.Red("Hata: %v", hata)
			continue
		}

		haberleriYazdir(haberListesi, tarihGizle, aciklamaGizle)

		hata = dosyayaKaydet(site.SiteAdi, haberListesi, tarihGizle, aciklamaGizle)//haberleri txt dosyasına burda yzdırıyoruz
		if hata != nil {
			color.Red("Dosyaya kaydetme hatasi: %v", hata)
		}

		fmt.Println()
	}
}