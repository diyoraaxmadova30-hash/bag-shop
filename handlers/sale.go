package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"shop/models"
	"strconv"
)

// ══════════════════════════════════════
// SALES
// ══════════════════════════════════════

var demoSales = []models.Sale{}
var demoNextSaleID = 1

func (h *Handler) Sales(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getSales(w, r)
	case http.MethodPost:
		h.createSale(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) SaleByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/sales/")
	if err != nil {
		fail(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getSale(w, r, id)
	case http.MethodPut:
		h.updateSale(w, r, id)
	case http.MethodDelete:
		h.deleteSale(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getSales(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	orderIDStr := r.URL.Query().Get("order_id")

	var userID, orderID int
	var err error
	if userIDStr != "" {
		userID, err = strconv.Atoi(userIDStr)
		if err != nil {
			fail(w, http.StatusBadRequest, "Noto'g'ri user_id")
			return
		}
	}
	if orderIDStr != "" {
		orderID, err = strconv.Atoi(orderIDStr)
		if err != nil {
			fail(w, http.StatusBadRequest, "Noto'g'ri order_id")
			return
		}
	}

	if h.demo {
		result := []models.Sale{}
		for _, s := range demoSales {
			if userID > 0 && s.UserID != userID {
				continue
			}
			if orderID > 0 && s.OrderID != orderID {
				continue
			}
			result = append(result, s)
		}
		ok(w, result)
		return
	}

	query := "SELECT id, order_id, product_id, user_id FROM sale WHERE 1=1"
	var args []interface{}
	argIdx := 1
	if userID > 0 {
		query += " AND user_id=$" + strconv.Itoa(argIdx)
		args = append(args, userID)
		argIdx++
	}
	if orderID > 0 {
		query += " AND order_id=$" + strconv.Itoa(argIdx)
		args = append(args, orderID)
	}
	query += " ORDER BY id"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	sales := []models.Sale{}
	for rows.Next() {
		var s models.Sale
		if err := rows.Scan(&s.ID, &s.OrderID, &s.ProductID, &s.UserID); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		sales = append(sales, s)
	}
	ok(w, sales)
}

func (h *Handler) getSale(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for _, s := range demoSales {
			if s.ID == id {
				ok(w, s)
				return
			}
		}
		fail(w, http.StatusNotFound, "Sotuv topilmadi")
		return
	}

	var s models.Sale
	err := h.db.QueryRow(
		"SELECT id, order_id, product_id, user_id FROM sale WHERE id=$1", id,
	).Scan(&s.ID, &s.OrderID, &s.ProductID, &s.UserID)
	if err == sql.ErrNoRows {
		fail(w, http.StatusNotFound, "Sotuv topilmadi")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	ok(w, s)
}

func (h *Handler) createSale(w http.ResponseWriter, r *http.Request) {
	var s models.Sale
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato: "+err.Error())
		return
	}
	if s.OrderID <= 0 || s.ProductID <= 0 || s.UserID <= 0 {
		fail(w, http.StatusBadRequest, "order_id, product_id va user_id majburiy")
		return
	}

	if h.demo {
		s.ID = demoNextSaleID
		demoNextSaleID++
		demoSales = append(demoSales, s)
		created(w, s)
		return
	}

	err := h.db.QueryRow(
		"INSERT INTO sale(order_id, product_id, user_id) VALUES($1, $2, $3) RETURNING id",
		s.OrderID, s.ProductID, s.UserID,
	).Scan(&s.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	created(w, s)
}

func (h *Handler) updateSale(w http.ResponseWriter, r *http.Request, id int) {
	var s models.Sale
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato")
		return
	}
	if s.OrderID <= 0 || s.ProductID <= 0 || s.UserID <= 0 {
		fail(w, http.StatusBadRequest, "order_id, product_id va user_id majburiy")
		return
	}
	s.ID = id

	if h.demo {
		for i, ds := range demoSales {
			if ds.ID == id {
				demoSales[i] = s
				ok(w, s)
				return
			}
		}
		fail(w, http.StatusNotFound, "Sotuv topilmadi")
		return
	}

	res, err := h.db.Exec(
		"UPDATE sale SET order_id=$1, product_id=$2, user_id=$3 WHERE id=$4",
		s.OrderID, s.ProductID, s.UserID, id,
	)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Sotuv topilmadi")
		return
	}
	ok(w, s)
}

func (h *Handler) deleteSale(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for i, s := range demoSales {
			if s.ID == id {
				demoSales = append(demoSales[:i], demoSales[i+1:]...)
				ok(w, map[string]string{"message": "Sotuv o'chirildi"})
				return
			}
		}
		fail(w, http.StatusNotFound, "Sotuv topilmadi")
		return
	}

	res, err := h.db.Exec("DELETE FROM sale WHERE id=$1", id)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Sotuv topilmadi")
		return
	}
	ok(w, map[string]string{"message": "Sotuv o'chirildi"})
}
