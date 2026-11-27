package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Картинки демо-товаров вшиваются в программу при сборке (папка seed/).
// Это заглушки: настоящие фото заменяются через админку.
//
//go:embed seed/*.jpg
var seedFS embed.FS

type seedCategory struct {
	Slug string
	Name Localized
	Sort int
}

type seedProduct struct {
	Category    string // slug категории
	Image       string // имя файла в seed/
	Price       int
	Sort        int
	Name        Localized
	Description Localized
}

var seedCategories = []seedCategory{
	{"chairs", Localized{"ru": "Кресла и стулья", "kk": "Креслолар мен орындықтар", "en": "Chairs", "zh": "椅子"}, 0},
	{"tables", Localized{"ru": "Столы", "kk": "Үстелдер", "en": "Tables", "zh": "桌子"}, 1},
	{"storage", Localized{"ru": "Хранение и диваны", "kk": "Сақтау және дивандар", "en": "Storage and sofas", "zh": "收纳与沙发"}, 2},
	{"lighting", Localized{"ru": "Освещение", "kk": "Жарықтандыру", "en": "Lighting", "zh": "照明"}, 3},
}

var seedProducts = []seedProduct{
	{"chairs", "5d999115-52cf-5e6b-81e9-962c22cd357d.jpg", 45000, 0,
		Localized{"ru": "Офисное кресло Nord", "kk": "Nord кеңсе креслосы", "en": "Nord office chair", "zh": "Nord 办公椅"},
		Localized{"ru": "Эргономичное кресло с поддержкой спины и регулировкой высоты.", "kk": "Арқаны қолдайтын және биіктігі реттелетін эргономикалық кресло.", "en": "Ergonomic chair with back support and height adjustment.", "zh": "带腰部支撑和高度调节的人体工学椅。"}},
	{"chairs", "9f6637e5-3cc3-51f7-9c26-b0b94c5f58df.jpg", 78000, 1,
		Localized{"ru": "Кресло Loft", "kk": "Loft креслосы", "en": "Loft armchair", "zh": "Loft 单人沙发椅"},
		Localized{"ru": "Мягкое кресло для гостиной в терракотовой обивке.", "kk": "Терракота түсті қаптамасы бар қонақ бөлмеге арналған жұмсақ кресло.", "en": "Soft living-room armchair in terracotta upholstery.", "zh": "客厅软座扶手椅,赤陶色面料。"}},
	{"chairs", "1a922a20-8f0c-55a3-b995-c0267bb8aff0.jpg", 22000, 2,
		Localized{"ru": "Барный стул Pin", "kk": "Pin бар орындығы", "en": "Pin bar stool", "zh": "Pin 吧凳"},
		Localized{"ru": "Лёгкий барный стул на металлических ножках.", "kk": "Металл аяқтарындағы жеңіл бар орындығы.", "en": "Light bar stool on metal legs.", "zh": "金属支脚的轻便吧凳。"}},
	{"tables", "8b04410e-6327-536e-8a01-48048dd2e469.jpg", 96000, 3,
		Localized{"ru": "Обеденный стол Oak", "kk": "Oak ас үстелі", "en": "Oak dining table", "zh": "Oak 橡木餐桌"},
		Localized{"ru": "Обеденный стол из массива дуба на шесть персон.", "kk": "Алты адамға арналған емен массивінен жасалған ас үстелі.", "en": "Solid oak dining table for six.", "zh": "六人位实木橡木餐桌。"}},
	{"tables", "779b1695-7d4c-58aa-8c34-8b6a4c63fe7b.jpg", 64000, 4,
		Localized{"ru": "Рабочий стол Desk One", "kk": "Desk One жұмыс үстелі", "en": "Desk One work desk", "zh": "Desk One 工作桌"},
		Localized{"ru": "Рабочий стол с тумбой на три ящика.", "kk": "Үш жәшігі бар тумбалы жұмыс үстелі.", "en": "Work desk with a three-drawer unit.", "zh": "带三层抽屉柜的工作桌。"}},
	{"storage", "8f796544-480a-57f5-b0bd-7364f22c6f61.jpg", 38000, 5,
		Localized{"ru": "Стеллаж Frame", "kk": "Frame сөресі", "en": "Frame shelving unit", "zh": "Frame 置物架"},
		Localized{"ru": "Открытый стеллаж на четыре полки.", "kk": "Төрт сөресі бар ашық сөре.", "en": "Open shelving unit with four shelves.", "zh": "四层开放式置物架。"}},
	{"storage", "2490ee07-516a-597d-92b8-915810de02da.jpg", 185000, 6,
		Localized{"ru": "Диван Cloud", "kk": "Cloud диваны", "en": "Cloud sofa", "zh": "Cloud 沙发"},
		Localized{"ru": "Двухместный диван с глубоким сиденьем.", "kk": "Терең отыратын жері бар екі орындық диван.", "en": "Two-seater sofa with a deep seat.", "zh": "深座双人沙发。"}},
	{"lighting", "2bef1ed9-bb54-561b-83ae-d4fe8a4a1472.jpg", 31000, 7,
		Localized{"ru": "Торшер Dusk", "kk": "Dusk торшері", "en": "Dusk floor lamp", "zh": "Dusk 落地灯"},
		Localized{"ru": "Торшер с тёплым рассеянным светом.", "kk": "Жылы шашыраңқы жарығы бар торшер.", "en": "Floor lamp with warm diffused light.", "zh": "光线柔和温暖的落地灯。"}},
	// у этого товара нет kk и zh: на сайте для них покажется русский текст
	{"lighting", "60319875-793e-52be-9cae-caee3b53f341.jpg", 17500, 8,
		Localized{"ru": "Настольная лампа Mint", "en": "Mint table lamp"},
		Localized{"ru": "Настольная лампа с абажуром цвета мяты.", "en": "Table lamp with a mint-coloured shade."}},
}

// seedDemoData заполняет пустую базу демо-данными: категории, товары, картинки.
// Если в базе уже есть товары или категории, ничего не делает.
func seedDemoData(ctx context.Context, db *pgxpool.Pool, uploadsDir string) error {
	var existing int64
	err := db.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM products) + (SELECT count(*) FROM categories)`).Scan(&existing)
	if err != nil {
		return fmt.Errorf("seed: count: %w", err)
	}
	if existing > 0 {
		log.Println("seed: database is not empty, demo data skipped")
		return nil
	}

	if uploadsDir != "" {
		for _, p := range seedProducts {
			data, err := seedFS.ReadFile("seed/" + p.Image)
			if err != nil {
				return fmt.Errorf("seed: read %s: %w", p.Image, err)
			}
			if err := os.WriteFile(filepath.Join(uploadsDir, p.Image), data, 0o644); err != nil {
				return fmt.Errorf("seed: write %s: %w", p.Image, err)
			}
		}
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("seed: begin: %w", err)
	}
	defer tx.Rollback(ctx)

	ids := map[string]string{}
	for _, c := range seedCategories {
		var id string
		err := tx.QueryRow(ctx,
			`INSERT INTO categories (slug, name, sort_order) VALUES ($1, $2, $3) RETURNING id::text`,
			c.Slug, c.Name, c.Sort).Scan(&id)
		if err != nil {
			return fmt.Errorf("seed: category %s: %w", c.Slug, err)
		}
		ids[c.Slug] = id
	}
	for _, p := range seedProducts {
		_, err := tx.Exec(ctx,
			`INSERT INTO products (name, description, price, image_url, sort_order, category_id)
			 VALUES ($1, $2, $3, $4, $5, $6::uuid)`,
			p.Name, p.Description, p.Price, "/uploads/"+p.Image, p.Sort, ids[p.Category])
		if err != nil {
			return fmt.Errorf("seed: product %s: %w", p.Name["ru"], err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("seed: commit: %w", err)
	}
	log.Printf("seed: added %d categories and %d products", len(seedCategories), len(seedProducts))
	return nil
}
