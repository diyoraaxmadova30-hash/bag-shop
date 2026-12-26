package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"shop/models"
	"strconv"
)

// ══════════════════════════════════════
// LIKES
// ══════════════════════════════════════

var demoLikes = []models.Like{}
var demoNextLikeID = 1

func (h *Handler) Likes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getLikes(w, r)
	case http.MethodPost:
		h.createLike(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) LikeByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/likes/")
	if err != nil {
		fail(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getLike(w, r, id)
	case http.MethodDelete:
		h.deleteLike(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getLikes(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	productIDStr := r.URL.Query().Get("product_id")

	var userID, productID int
	var err error
	if userIDStr != "" {
		userID, err = strconv.Atoi(userIDStr)
		if err != nil {
			fail(w, http.StatusBadRequest, "Noto'g'ri user_id")
			return
		}
	}
	if productIDStr != "" {
		productID, err = strconv.Atoi(productIDStr)
		if err != nil {
			fail(w, http.StatusBadRequest, "Noto'g'ri product_id")
			return
		}
	}

	if h.demo {
		result := []models.Like{}
		for _, l := range demoLikes {
			if userID > 0 && l.UserID != userID {
				continue
			}
			if productID > 0 && l.ProductID != productID {
				continue
			}
			result = append(result, l)
		}
		ok(w, result)
		return
	}

	query := "SELECT id, product_id, user_id FROM likes WHERE 1=1"
	var args []interface{}
	argIdx := 1
	if userID > 0 {
		query += " AND user_id=$" + strconv.Itoa(argIdx)
		args = append(args, userID)
		argIdx++
	}
	if productID > 0 {
		query += " AND product_id=$" + strconv.Itoa(argIdx)
		args = append(args, productID)
	}
	query += " ORDER BY id"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	likes := []models.Like{}
	for rows.Next() {
		var l models.Like
		if err := rows.Scan(&l.ID, &l.ProductID, &l.UserID); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		likes = append(likes, l)
	}
	ok(w, likes)
}

func (h *Handler) getLike(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for _, l := range demoLikes {
			if l.ID == id {
				ok(w, l)
				return
			}
		}
		fail(w, http.StatusNotFound, "Like topilmadi")
		return
	}

	var l models.Like
	err := h.db.QueryRow(
		"SELECT id, product_id, user_id FROM likes WHERE id=$1", id,
	).Scan(&l.ID, &l.ProductID, &l.UserID)
	if err == sql.ErrNoRows {
		fail(w, http.StatusNotFound, "Like topilmadi")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	ok(w, l)
}

func (h *Handler) createLike(w http.ResponseWriter, r *http.Request) {
	var l models.Like
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato: "+err.Error())
		return
	}
	if l.ProductID <= 0 || l.UserID <= 0 {
		fail(w, http.StatusBadRequest, "product_id va user_id majburiy")
		return
	}

	if h.demo {
		for _, existing := range demoLikes {
			if existing.ProductID == l.ProductID && existing.UserID == l.UserID {
				fail(w, http.StatusConflict, "Like allaqachon bosilgan")
				return
			}
		}
		l.ID = demoNextLikeID
		demoNextLikeID++
		demoLikes = append(demoLikes, l)
		created(w, l)
		return
	}

	var existID int
	err := h.db.QueryRow(
		"SELECT id FROM likes WHERE product_id=$1 AND user_id=$2",
		l.ProductID, l.UserID,
	).Scan(&existID)
	if err == nil && existID > 0 {
		fail(w, http.StatusConflict, "Like allaqachon bosilgan")
		return
	}
	if err != nil && err != sql.ErrNoRows {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = h.db.QueryRow(
		"INSERT INTO likes(product_id, user_id) VALUES($1, $2) RETURNING id",
		l.ProductID, l.UserID,
	).Scan(&l.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	created(w, l)
}

func (h *Handler) deleteLike(w http.ResponseWriter, r *http.Request, id int) {
	// if h.demo {
	// 	for i, l := range demoLikes {
	// 		if l.ID == id {
	// 			demoLikes = append(demoLikes[:i], demoLikes[i+1:]...)
	// 			ok(w, map[string]string{"message": "Like o'chirildi"})
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Like topilmadi")
	// 	return
	// }

	res, err := h.db.Exec("DELETE FROM likes WHERE id=$1", id)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Like topilmadi")
		return
	}
	ok(w, map[string]string{"message": "Like o'chirildi"})
}
