package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const pageSize = 20

// ---------- публичные ----------

// publicProduct это товар на одном языке, как его видит посетитель сайта.
type publicProduct struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	ImageURL    string `json:"image_url"`

	Category *publicCategory `json:"category"`
}

// toPublic собирает публичный товар. Категория показывается, только если она активна.
func toPublic(p Product, lang string, cats map[string]Category) publicProduct {
	pub := publicProduct{
		ID:          p.ID,
		Name:        p.Name.In(lang),
		Description: p.Description.In(lang),
		Price:       p.Price,
		ImageURL:    p.ImageURL,
	}
	if p.CategoryID != nil {
		if c, ok := cats[*p.CategoryID]; ok {
			cat := toPublicCategory(c, lang)
			pub.Category = &cat
		}
	}
	return pub
}

// requestLang читает ?lang=, а при неизвестном значении возвращает ru.
func requestLang(r *http.Request) string {
	lang := r.URL.Query().Get("lang")
	if validLang(lang) {
		return lang
	}
	return "ru"
}

// GET /api/products?lang=kk
func (a *API) listProducts(w http.ResponseWriter, r *http.Request) {
	lang := requestLang(r)

	products, err := a.products.ListActive(r.Context(), r.URL.Query().Get("category"))
	if err != nil {
		log.Printf("list products error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	cats, err := a.categories.ActiveMap(r.Context())
	if err != nil {
		log.Printf("list products: categories error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	out := make([]publicProduct, 0, len(products))
	for _, p := range products {
		out = append(out, toPublic(p, lang, cats))
	}
	writeJSON(w, http.StatusOK, out)
}

// GET /api/products/{id}?lang=kk
func (a *API) getProduct(w http.ResponseWriter, r *http.Request) {
	lang := requestLang(r)

	p, found, err := a.products.GetActive(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("get product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	cats, err := a.categories.ActiveMap(r.Context())
	if err != nil {
		log.Printf("get product: categories error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, toPublic(p, lang, cats))
}

// ---------- админские ----------

// adminProduct это товар со всеми языками и отметкой о заполненных переводах.
type adminProduct struct {
	Product
	Translations map[string]bool `json:"translations"`
}

func toAdmin(p Product) adminProduct {
	tr := make(map[string]bool, len(langs))
	for _, l := range langs {
		tr[l] = p.Name[l] != "" && p.Description[l] != ""
	}
	p.Name = fullLocalized(p.Name)
	p.Description = fullLocalized(p.Description)
	return adminProduct{Product: p, Translations: tr}
}

// productInput это то, что админ присылает при создании и изменении товара.
type productInput struct {
	Name        Localized `json:"name"`
	Description Localized `json:"description"`
	Price       *int      `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsActive    *bool     `json:"is_active"`
	SortOrder   int       `json:"sort_order"`
	CategoryID  *string   `json:"category_id"`
}

// checkLocalized проверяет переводимое поле: известные языки, длина, обязательный русский.
// Ошибки записывает в fields под ключами вида "name.ru". Возвращает очищенный текст.
func checkLocalized(fields map[string]string, field string, m Localized, max int) Localized {
	clean := Localized{}
	for k, v := range m {
		if !validLang(k) {
			fields[field+"."+k] = "invalid_format"
			continue
		}
		v = strings.TrimSpace(v)
		if utf8.RuneCountInString(v) > max {
			fields[field+"."+k] = "too_long"
			continue
		}
		if v != "" {
			clean[k] = v
		}
	}
	if clean["ru"] == "" {
		if _, bad := fields[field+".ru"]; !bad {
			fields[field+".ru"] = "required"
		}
	}
	return clean
}

// validate проверяет данные. Если есть ошибки, возвращает карту поле -> код причины.
func (in productInput) validate() (productData, map[string]string) {
	fields := map[string]string{}

	name := checkLocalized(fields, "name", in.Name, 150)
	desc := checkLocalized(fields, "description", in.Description, 1000)

	price := 0
	switch {
	case in.Price == nil:
		fields["price"] = "required"
	case *in.Price < 0 || *in.Price > maxPrice:
		fields["price"] = "out_of_range"
	default:
		price = *in.Price
	}

	image := strings.TrimSpace(in.ImageURL)
	if image == "" {
		fields["image_url"] = "required"
	} else if utf8.RuneCountInString(image) > 500 {
		fields["image_url"] = "too_long"
	}

	if in.SortOrder < -maxSortOrder || in.SortOrder > maxSortOrder {
		fields["sort_order"] = "out_of_range"
	}

	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}

	// пустая строка или null значит "без категории"
	var categoryID *string
	if in.CategoryID != nil {
		if v := strings.TrimSpace(*in.CategoryID); v != "" {
			categoryID = &v
		}
	}

	return productData{
		Name:        name,
		Description: desc,
		Price:       price,
		ImageURL:    image,
		IsActive:    active,
		SortOrder:   in.SortOrder,
		CategoryID:  categoryID,
	}, fields
}

// GET /api/admin/products?page=1&search=диван&status=all
func (a *API) adminListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page, err := strconv.Atoi(q.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	status := q.Get("status")
	if status == "" {
		status = "all"
	}
	if status != "all" && status != "active" && status != "hidden" {
		writeValidation(w, map[string]string{"status": "invalid_format"})
		return
	}

	// category_id: пусто (все), none (без категории) или UUID
	categoryID := q.Get("category_id")
	if categoryID != "" && categoryID != "none" && !uuidRe.MatchString(categoryID) {
		writeValidation(w, map[string]string{"category_id": "invalid_format"})
		return
	}

	search := strings.TrimSpace(q.Get("search"))

	items, total, err := a.products.AdminList(r.Context(), search, status, categoryID, page)
	if err != nil {
		log.Printf("admin list products error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	out := make([]adminProduct, 0, len(items))
	for _, p := range items {
		out = append(out, toAdmin(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":     out,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GET /api/admin/products/{id}
func (a *API) adminGetProduct(w http.ResponseWriter, r *http.Request) {
	p, found, err := a.products.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("admin get product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	writeJSON(w, http.StatusOK, toAdmin(p))
}

// POST /api/admin/products
func (a *API) adminCreateProduct(w http.ResponseWriter, r *http.Request) {
	var in productInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	if !a.checkCategory(w, r, data.CategoryID) {
		return
	}

	p, err := a.products.Create(r.Context(), data)
	if err != nil {
		log.Printf("create product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, toAdmin(p))
}

// PUT /api/admin/products/{id}
func (a *API) adminUpdateProduct(w http.ResponseWriter, r *http.Request) {
	var in productInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	if !a.checkCategory(w, r, data.CategoryID) {
		return
	}

	id := r.PathValue("id")

	// читаем старый товар, чтобы знать, какую картинку он использовал
	old, found, err := a.products.Get(r.Context(), id)
	if err != nil {
		log.Printf("update product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	p, found, err := a.products.Update(r.Context(), id, data)
	if err != nil {
		log.Printf("update product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	// картинку заменили: старый файл больше не нужен
	if old.ImageURL != p.ImageURL {
		a.removeImage(r.Context(), old.ImageURL)
	}
	writeJSON(w, http.StatusOK, toAdmin(p))
}

// DELETE /api/admin/products/{id}
func (a *API) adminDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	// читаем товар до удаления, чтобы потом убрать его картинку
	old, found, err := a.products.Get(r.Context(), id)
	if err != nil {
		log.Printf("delete product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	deleted, err := a.products.Delete(r.Context(), id)
	if err != nil {
		log.Printf("delete product error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}

	a.removeImage(r.Context(), old.ImageURL)
	w.WriteHeader(http.StatusNoContent)
}
