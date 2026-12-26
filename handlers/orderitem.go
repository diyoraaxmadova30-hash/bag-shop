package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"shop/models"
	"strconv"
)

// ══════════════════════════════════════
// ORDER ITEMS
// ══════════════════════════════════════

var demoOrderItems = []models.OrderItem{}
var demoNextOrderItemID = 1

func (h *Handler) OrderItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getOrderItems(w, r)
	case http.MethodPost:
		h.createOrderItem(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) OrderItemByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/orderitems/")
	if err != nil {
		fail(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getOrderItem(w, r, id)
	case http.MethodPut:
		h.updateOrderItem(w, r, id)
	case http.MethodDelete:
		h.deleteOrderItem(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getOrderItems(w http.ResponseWriter, r *http.Request) {
	orderIDStr := r.URL.Query().Get("orderid")
	var orderID int
	var err error
	if orderIDStr != "" {
		orderID, err = strconv.Atoi(orderIDStr)
		if err != nil {
			fail(w, http.StatusBadRequest, "Noto'g'ri orderid")
			return
		}
	}

	// if h.demo {
	// 	result := []models.OrderItem{}
	// 	for _, item := range demoOrderItems {
	// 		if orderID > 0 && item.OrderID != orderID {
	// 			continue
	// 		}
	// 		result = append(result, item)
	// 	}
	// 	ok(w, result)
	// 	return
	// }

	var rows *sql.Rows
	if orderID > 0 {
		rows, err = h.db.Query(
			"SELECT id, orderid, product, amount, price FROM orderitems WHERE orderid=$1 ORDER BY id",
			orderID,
		)
	} else {
		rows, err = h.db.Query(
			"SELECT id, orderid, product, amount, price FROM orderitems ORDER BY id",
		)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	items := []models.OrderItem{}
	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Amount, &item.Price); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		items = append(items, item)
	}
	ok(w, items)
}

func (h *Handler) getOrderItem(w http.ResponseWriter, r *http.Request, id int) {
	// if h.demo {
	// 	for _, item := range demoOrderItems {
	// 		if item.ID == id {
	// 			ok(w, item)
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Buyurtma elementi topilmadi")
	// 	return
	// }

	var item models.OrderItem
	err := h.db.QueryRow(
		"SELECT id, orderid, product, amount, price FROM orderitems WHERE id=$1", id,
	).Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Amount, &item.Price)
	if err == sql.ErrNoRows {
		fail(w, http.StatusNotFound, "Buyurtma elementi topilmadi")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	ok(w, item)
}

func (h *Handler) createOrderItem(w http.ResponseWriter, r *http.Request) {
	var item models.OrderItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato: "+err.Error())
		return
	}
	if item.OrderID <= 0 || item.ProductID <= 0 {
		fail(w, http.StatusBadRequest, "orderid va product majburiy")
		return
	}
	if item.Amount <= 0 {
		item.Amount = 1
	}

	// if h.demo {
	// 	item.ID = demoNextOrderItemID
	// 	demoNextOrderItemID++
	// 	demoOrderItems = append(demoOrderItems, item)
	// 	created(w, item)
	// 	return
	// }

	err := h.db.QueryRow(
		"INSERT INTO orderitems(orderid, product, amount, price) VALUES($1, $2, $3, $4) RETURNING id",
		item.OrderID, item.ProductID, item.Amount, item.Price,
	).Scan(&item.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	created(w, item)
}

func (h *Handler) updateOrderItem(w http.ResponseWriter, r *http.Request, id int) {
	var item models.OrderItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato")
		return
	}
	if item.OrderID <= 0 || item.ProductID <= 0 {
		fail(w, http.StatusBadRequest, "orderid va product majburiy")
		return
	}
	if item.Amount <= 0 {
		item.Amount = 1
	}
	item.ID = id

	// if h.demo {
	// 	for i, di := range demoOrderItems {
	// 		if di.ID == id {
	// 			demoOrderItems[i] = item
	// 			ok(w, item)
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Buyurtma elementi topilmadi")
	// 	return
	// }

	res, err := h.db.Exec(
		"UPDATE orderitems SET orderid=$1, product=$2, amount=$3, price=$4 WHERE id=$5",
		item.OrderID, item.ProductID, item.Amount, item.Price, id,
	)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Buyurtma elementi topilmadi")
		return
	}
	ok(w, item)
}

func (h *Handler) deleteOrderItem(w http.ResponseWriter, r *http.Request, id int) {
	// if h.demo {
	// 	for i, item := range demoOrderItems {
	// 		if item.ID == id {
	// 			demoOrderItems = append(demoOrderItems[:i], demoOrderItems[i+1:]...)
	// 			ok(w, map[string]string{"message": "Buyurtma elementi o'chirildi"})
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Buyurtma elementi topilmadi")
	// 	return
	// }

	res, err := h.db.Exec("DELETE FROM orderitems WHERE id=$1", id)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Buyurtma elementi topilmadi")
		return
	}
	ok(w, map[string]string{"message": "Buyurtma elementi o'chirildi"})
}
