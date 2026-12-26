package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"shop/models"
)

// ══════════════════════════════════════
// MESSAGES
// ══════════════════════════════════════

var demoMessages = []models.Message{}
var demoNextMessageID = 1

func (h *Handler) Messages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getMessages(w, r)
	case http.MethodPost:
		h.createMessage(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) MessageByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/messages/")
	if err != nil {
		fail(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getMessage(w, r, id)
	case http.MethodPut:
		h.updateMessage(w, r, id)
	case http.MethodDelete:
		h.deleteMessage(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getMessages(w http.ResponseWriter, r *http.Request) {
	chatID := r.URL.Query().Get("chatid")

	// if h.demo {
	// 	result := []models.Message{}
	// 	for _, m := range demoMessages {
	// 		if chatID != "" && m.ChatID != chatID {
	// 			continue
	// 		}
	// 		result = append(result, m)
	// 	}
	// 	ok(w, result)
	// 	return
	// }

	var rows *sql.Rows
	var err error
	if chatID != "" {
		rows, err = h.db.Query("SELECT id, content, chatid FROM message WHERE chatid=$1 ORDER BY id", chatID)
	} else {
		rows, err = h.db.Query("SELECT id, content, chatid FROM message ORDER BY id")
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	messages := []models.Message{}
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.Content, &m.ChatID); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		messages = append(messages, m)
	}
	ok(w, messages)
}

func (h *Handler) getMessage(w http.ResponseWriter, r *http.Request, id int) {
	// if h.demo {
	// 	for _, m := range demoMessages {
	// 		if m.ID == id {
	// 			ok(w, m)
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Xabar topilmadi")
	// 	return
	// }

	var m models.Message
	err := h.db.QueryRow(
		"SELECT id, content, chatid FROM message WHERE id=$1", id,
	).Scan(&m.ID, &m.Content, &m.ChatID)
	if err == sql.ErrNoRows {
		fail(w, http.StatusNotFound, "Xabar topilmadi")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	ok(w, m)
}

func (h *Handler) createMessage(w http.ResponseWriter, r *http.Request) {
	var m models.Message
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato: "+err.Error())
		return
	}
	if m.Content == "" || m.ChatID == "" {
		fail(w, http.StatusBadRequest, "content va chat_id majburiy")
		return
	}

	

	err := h.db.QueryRow(
		"INSERT INTO message(content, chatid) VALUES($1, $2) RETURNING id",
		m.Content, m.ChatID,
	).Scan(&m.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	created(w, m)
}

func (h *Handler) updateMessage(w http.ResponseWriter, r *http.Request, id int) {
	var m models.Message
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato")
		return
	}
	if m.Content == "" || m.ChatID == "" {
		fail(w, http.StatusBadRequest, "content va chatid majburiy")
		return
	}
	m.ID = id

	// if h.demo {
	// 	for i, dm := range demoMessages {
	// 		if dm.ID == id {
	// 			demoMessages[i] = m
	// 			ok(w, m)
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Xabar topilmadi")
	// 	return
	// }

	res, err := h.db.Exec(
		"UPDATE message SET content=$1, chatid=$2 WHERE id=$3",
		m.Content, m.ChatID, id,
	)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Xabar topilmadi")
		return
	}
	ok(w, m)
}

func (h *Handler) deleteMessage(w http.ResponseWriter, r *http.Request, id int) {
	// if h.demo {
	// 	for i, m := range demoMessages {
	// 		if m.ID == id {
	// 			demoMessages = append(demoMessages[:i], demoMessages[i+1:]...)
	// 			ok(w, map[string]string{"message": "Xabar o'chirildi"})
	// 			return
	// 		}
	// 	}
	// 	fail(w, http.StatusNotFound, "Xabar topilmadi")
	// 	return
	// }

	res, err := h.db.Exec("DELETE FROM message WHERE id=$1", id)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Xabar topilmadi")
		return
	}
	ok(w, map[string]string{"message": "Xabar o'chirildi"})
}
