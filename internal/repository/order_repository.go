package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"vanessa-laundry-structured/internal/model"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) List(ctx context.Context, filter model.OrderFilter) ([]model.OrderSummary, error) {
	query := `
		SELECT o.id_order, o.no_order, p.nama, p.no_telepon,
			COALESCE((
				SELECT GROUP_CONCAT(DISTINCT l.nama_layanan ORDER BY l.nama_layanan SEPARATOR ', ')
				FROM detail_order d
				JOIN layanan l ON l.id_layanan = d.id_layanan
				WHERE d.id_order = o.id_order
			), '') AS layanan,
			o.tgl_masuk, o.tgl_estimasi, o.status, o.total_tagihan,
			COALESCE((
				SELECT SUM(pb.jumlah_bayar)
				FROM pembayaran pb
				WHERE pb.id_order = o.id_order
			), 0) AS total_dibayar
		FROM laundry_order o
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan`

	conditions := make([]string, 0, 3)
	args := make([]interface{}, 0, 4)
	if filter.Search != "" {
		conditions = append(conditions, "(p.nama LIKE ? OR o.no_order LIKE ? OR p.no_telepon LIKE ?)")
		pattern := "%" + filter.Search + "%"
		args = append(args, pattern, pattern, pattern)
	}
	if filter.Status != "" {
		conditions = append(conditions, "o.status = ?")
		args = append(args, filter.Status)
	}
	if filter.DateFrom != "" {
		conditions = append(conditions, "o.tgl_masuk >= ?")
		args = append(args, filter.DateFrom)
	}
	if filter.DateTo != "" {
		conditions = append(conditions, "o.tgl_masuk <= ?")
		args = append(args, filter.DateTo)
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY o.tgl_masuk DESC, o.id_order DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]model.OrderSummary, 0)
	for rows.Next() {
		var order model.OrderSummary
		if err := rows.Scan(
			&order.ID,
			&order.Number,
			&order.CustomerName,
			&order.CustomerPhone,
			&order.Services,
			&order.EntryDate,
			&order.EstimatedDate,
			&order.Status,
			&order.TotalAmount,
			&order.PaidAmount,
		); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepository) Detail(ctx context.Context, id int64) (model.OrderDetail, error) {
	var detail model.OrderDetail
	var customerAddress, notes sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT o.id_order, o.no_order, p.nama, p.no_telepon, p.alamat,
			o.tgl_masuk, o.tgl_estimasi, o.status, o.total_tagihan,
			o.catatan, COALESCE((
				SELECT SUM(pb.jumlah_bayar)
				FROM pembayaran pb
				WHERE pb.id_order = o.id_order
			), 0) AS total_dibayar
		FROM laundry_order o
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		WHERE o.id_order = ?`, id).Scan(
		&detail.ID,
		&detail.Number,
		&detail.CustomerName,
		&detail.CustomerPhone,
		&customerAddress,
		&detail.EntryDate,
		&detail.EstimatedDate,
		&detail.Status,
		&detail.TotalAmount,
		&notes,
		&detail.PaidAmount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.OrderDetail{}, model.ErrOrderNotFound
	}
	if err != nil {
		return model.OrderDetail{}, err
	}
	detail.CustomerAddress = customerAddress.String
	detail.Notes = notes.String

	rows, err := r.db.QueryContext(ctx, `
		SELECT l.nama_layanan, d.jumlah, d.harga_satuan, d.subtotal
		FROM detail_order d
		JOIN layanan l ON l.id_layanan = d.id_layanan
		WHERE d.id_order = ?
		ORDER BY d.id_detail`, id)
	if err != nil {
		return model.OrderDetail{}, err
	}
	for rows.Next() {
		var line model.OrderLine
		if err := rows.Scan(&line.ServiceName, &line.Quantity, &line.UnitPrice, &line.Subtotal); err != nil {
			rows.Close()
			return model.OrderDetail{}, err
		}
		detail.Lines = append(detail.Lines, line)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return model.OrderDetail{}, err
	}
	if err := rows.Close(); err != nil {
		return model.OrderDetail{}, err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT rs.status, rs.waktu, u.nama
		FROM riwayat_status rs
		JOIN pengguna u ON u.id_pengguna = rs.id_pengguna
		WHERE rs.id_order = ?
		ORDER BY rs.waktu, rs.id_riwayat`, id)
	if err != nil {
		return model.OrderDetail{}, err
	}
	for rows.Next() {
		var history model.StatusHistory
		if err := rows.Scan(&history.Status, &history.Time, &history.User); err != nil {
			rows.Close()
			return model.OrderDetail{}, err
		}
		detail.StatusHistory = append(detail.StatusHistory, history)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return model.OrderDetail{}, err
	}
	if err := rows.Close(); err != nil {
		return model.OrderDetail{}, err
	}

	rows, err = r.db.QueryContext(ctx, `
		SELECT pb.tgl_bayar, pb.metode, pb.jumlah_bayar, u.nama
		FROM pembayaran pb
		JOIN pengguna u ON u.id_pengguna = pb.id_pengguna
		WHERE pb.id_order = ?
		ORDER BY pb.tgl_bayar, pb.id_pembayaran`, id)
	if err != nil {
		return model.OrderDetail{}, err
	}
	for rows.Next() {
		var payment model.Payment
		if err := rows.Scan(&payment.Date, &payment.Method, &payment.Amount, &payment.User); err != nil {
			rows.Close()
			return model.OrderDetail{}, err
		}
		detail.Payments = append(detail.Payments, payment)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return model.OrderDetail{}, err
	}
	if err := rows.Close(); err != nil {
		return model.OrderDetail{}, err
	}

	return detail, nil
}
