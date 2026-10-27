package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var orderStatuses = map[string]bool{
	"new":         true,
	"in_progress": true,
	"done":        true,
	"cancelled":   true,
}

// allowedFrom: из каких статусов можно перейти в указанный.
// В new вернуться нельзя, из done и cancelled уйти нельзя.
var allowedFrom = map[string][]string{
	"in_progress": {"new"},
	"done":        {"in_progress"},
	"cancelled":   {"new", "in_progress"},
}

var (
	errProductNotFound = errors.New("product not found")
	errOrderNotFound   = errors.New("order not found")
	errBadTransition   = errors.New("invalid status transition")
)

type Order struct {
	ID            string    `json:"id"`
	Number        int       `json:"number"`
	ProductID     *string   `json:"product_id"`
	ProductName   *string   `json:"product_name"`
	ProductPrice  *int      `json:"product_price"`
	Quantity      int       `json:"quantity"`
	Total         *int      `json:"total"`
	CustomerName  string    `json:"customer_name"`
	CustomerPhone string    `json:"customer_phone"`
	CustomerEmail *string   `json:"customer_email"`
	Comment       *string   `json:"comment"`
	Lang          string    `json:"lang"`
	Status        string    `json:"status"`
	TelegramSent  bool      `json:"telegram_sent"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// orderData это проверенные данные новой заявки.
type orderData struct {
	ProductID string // пусто для общей заявки
	Quantity  int
	Name      string
	Phone     string
	Email     *string
	Comment   *string
	Lang      string
}

const orderCols = `id::text, number, product_id::text, product_name, product_price, quantity,
	customer_name, customer_phone, customer_email, comment, lang, status, telegram_sent,
	created_at, updated_at`

func scanOrder(row rowScanner) (Order, error) {
	var o Order
	err := row.Scan(&o.ID, &o.Number, &o.ProductID, &o.ProductName, &o.ProductPrice,
		&o.Quantity, &o.CustomerName, &o.CustomerPhone, &o.CustomerEmail, &o.Comment,
		&o.Lang, &o.Status, &o.TelegramSent, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return Order{}, err
	}
	if o.ProductPrice != nil {
		total := *o.ProductPrice * o.Quantity
		o.Total = &total
	}
	return o, nil
}

// OrderStore работает с таблицей orders.
type OrderStore struct {
	db *pgxpool.Pool
}

func NewOrderStore(db *pgxpool.Pool) *OrderStore {
	return &OrderStore{db: db}
}

// Create сохраняет заявку. Для заявки на товар в нее копируются
// название (RU) и цена товара на момент заказа.
// Если товара нет или он скрыт, возвращает errProductNotFound.
func (s *OrderStore) Create(ctx context.Context, d orderData) (Order, error) {
	if d.ProductID == "" {
		return scanOrder(s.db.QueryRow(ctx,
			`INSERT INTO orders (quantity, customer_name, customer_phone, customer_email, comment, lang)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+orderCols,
			d.Quantity, d.Name, d.Phone, d.Email, d.Comment, d.Lang))
	}

	o, err := scanOrder(s.db.QueryRow(ctx,
		`INSERT INTO orders (product_id, product_name, product_price, quantity,
		                     customer_name, customer_phone, customer_email, comment, lang)
		 SELECT p.id, p.name ->> 'ru', p.price, $2::integer,
		        $3::text, $4::text, $5::text, $6::text, $7::text
		   FROM products p
		  WHERE p.id = $1::uuid AND p.is_active
		 RETURNING `+orderCols,
		d.ProductID, d.Quantity, d.Name, d.Phone, d.Email, d.Comment, d.Lang))
	if isNotFound(err) {
		return Order{}, errProductNotFound
	}
	return o, err
}

func (s *OrderStore) Get(ctx context.Context, id string) (Order, bool, error) {
	o, err := scanOrder(s.db.QueryRow(ctx,
		`SELECT `+orderCols+` FROM orders WHERE id = $1::uuid`, id))
	if isNotFound(err) {
		return Order{}, false, nil
	}
	if err != nil {
		return Order{}, false, err
	}
	return o, true, nil
}

type orderFilter struct {
	Status string     // пусто = все
	From   *time.Time // включительно
	To     *time.Time // не включая
	Page   int
}

// AdminList возвращает страницу заявок, общее количество с учетом фильтров
// и количество новых заявок во всей базе.
func (s *OrderStore) AdminList(ctx context.Context, f orderFilter) ([]Order, int, int, error) {
	where := []string{}
	args := []any{}

	if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	if f.From != nil {
		args = append(args, *f.From)
		where = append(where, fmt.Sprintf("created_at >= $%d", len(args)))
	}
	if f.To != nil {
		args = append(args, *f.To)
		where = append(where, fmt.Sprintf("created_at < $%d", len(args)))
	}

	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := s.db.QueryRow(ctx, "SELECT count(*) FROM orders"+cond, args...).Scan(&total); err != nil {
		return nil, 0, 0, err
	}

	var newCount int
	if err := s.db.QueryRow(ctx, "SELECT count(*) FROM orders WHERE status = 'new'").Scan(&newCount); err != nil {
		return nil, 0, 0, err
	}

	pageArgs := append(append([]any{}, args...), pageSize, (f.Page-1)*pageSize)
	query := fmt.Sprintf(
		"SELECT %s FROM orders%s ORDER BY created_at DESC, number DESC LIMIT $%d OFFSET $%d",
		orderCols, cond, len(args)+1, len(args)+2)

	rows, err := s.db.Query(ctx, query, pageArgs...)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	list := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, 0, err
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, err
	}
	return list, total, newCount, nil
}

// UpdateStatus меняет статус, если переход разрешен.
// Возвращает errOrderNotFound или errBadTransition.
func (s *OrderStore) UpdateStatus(ctx context.Context, id, to string) (Order, error) {
	o, err := scanOrder(s.db.QueryRow(ctx,
		`UPDATE orders
		    SET status = $2, updated_at = now()
		  WHERE id = $1::uuid AND status = ANY($3::text[])
		  RETURNING `+orderCols,
		id, to, allowedFrom[to]))
	if err == nil {
		return o, nil
	}
	if !isNotFound(err) {
		return Order{}, err
	}

	// строка не обновилась: заявки нет или переход не разрешен
	_, found, gerr := s.Get(ctx, id)
	if gerr != nil {
		return Order{}, gerr
	}
	if !found {
		return Order{}, errOrderNotFound
	}
	return Order{}, errBadTransition
}
