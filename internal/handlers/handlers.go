package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"order-service/internal/cashe"
	"order-service/internal/models"
)

func GetOrder(db *sql.DB, cache *cache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		uid := vars["order_uid"]

		// Проверка кэша
		if order, ok := cache.Load(uid); ok {
			json.NewEncoder(w).Encode(order)
			return
		}

		// Запрос в DB
		var o models.Order
		var dateCreated time.Time
		err := db.QueryRow(`SELECT o.track_number, o.entry, o.locale, o.internal_signature, o.customer_id, o.delivery_service, o.shardkey, o.sm_id, o.date_created, o.oof_shard,
			d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
			p.transaction, p.request_id, p.currency, p.provider, p.amount, p.payment_dt, p.bank, p.delivery_cost, p.goods_total, p.custom_fee
			FROM orders o
			JOIN delivery d ON o.order_uid = d.order_uid
			JOIN payment p ON o.order_uid = p.order_uid
			WHERE o.order_uid = $1`, uid).Scan(&o.TrackNumber, &o.Entry, &o.Locale, &o.InternalSignature, &o.CustomerID, &o.DeliveryService, &o.Shardkey, &o.SmID, &dateCreated, &o.OofShard,
			&o.Delivery.Name, &o.Delivery.Phone, &o.Delivery.Zip, &o.Delivery.City, &o.Delivery.Address, &o.Delivery.Region, &o.Delivery.Email,
			&o.Payment.Transaction, &o.Payment.RequestID, &o.Payment.Currency, &o.Payment.Provider, &o.Payment.Amount, &o.Payment.PaymentDt, &o.Payment.Bank, &o.Payment.DeliveryCost, &o.Payment.GoodsTotal, &o.Payment.CustomFee)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Order not found", http.StatusNotFound)
			} else {
				http.Error(w, "DB error", http.StatusInternalServerError)
			}
			return
		}
		o.OrderUID = uid
		o.DateCreated = dateCreated.Format("2006-01-02T15:04:05Z")

		// Items
		rows, err := db.Query(`SELECT chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status FROM items WHERE order_uid = $1`, uid)
		if err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var item models.Item
			err := rows.Scan(&item.ChrtID, &item.TrackNumber, &item.Price, &item.Rid, &item.Name, &item.Sale, &item.Size, &item.TotalPrice, &item.NmID, &item.Brand, &item.Status)
			if err != nil {
				http.Error(w, "DB error", http.StatusInternalServerError)
				return
			}
			o.Items = append(o.Items, item)
		}

		// Сохранение в кэш
		cache.Store(uid, o)

		json.NewEncoder(w).Encode(o)
	}
}
