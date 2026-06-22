package routes

import (
	"database/sql"
	"net/http"

	"penjualan_kompor/server/config"
	"penjualan_kompor/server/handlers"
	"penjualan_kompor/server/middleware"
)

func Setup(mux *http.ServeMux, db *sql.DB, cfg *config.Config) {
	authH := handlers.NewAuthHandler(db, cfg)
	userH := handlers.NewUserHandler(db)
	empH := handlers.NewEmployeeHandler(db)
	kasH := handlers.NewKasHandler(db)
	pengajuanH := handlers.NewPengajuanHandler(db)
	penjualanH := handlers.NewPenjualanHandler(db)
	tagihanH := handlers.NewTagihanHandler(db)
	setoranH := handlers.NewSetoranHandler(db)
	gudangH := handlers.NewGudangHandler(db)
	penggajianH := handlers.NewPenggajianHandler(db)

	authMw := middleware.Auth(cfg.JWTSecret)

	// Public
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.Handle("GET /api/auth/me", authMw(http.HandlerFunc(authH.Me)))

	// Users
	mux.Handle("GET /api/users", authMw(http.HandlerFunc(userH.List)))
	mux.Handle("GET /api/users/{id}", authMw(http.HandlerFunc(userH.GetByID)))
	mux.Handle("POST /api/users", authMw(http.HandlerFunc(userH.Create)))
	mux.Handle("PUT /api/users/{id}", authMw(http.HandlerFunc(userH.Update)))
	mux.Handle("DELETE /api/users/{id}", authMw(http.HandlerFunc(userH.Delete)))

	// Employee Positions & Employees
	mux.Handle("GET /api/employee-positions", authMw(http.HandlerFunc(empH.ListPositions)))
	mux.Handle("GET /api/employees", authMw(http.HandlerFunc(empH.List)))
	mux.Handle("GET /api/employees/{id}", authMw(http.HandlerFunc(empH.GetByID)))
	mux.Handle("POST /api/employees", authMw(http.HandlerFunc(empH.Create)))
	mux.Handle("PUT /api/employees/{id}", authMw(http.HandlerFunc(empH.Update)))
	mux.Handle("DELETE /api/employees/{id}", authMw(http.HandlerFunc(empH.Delete)))

	// Kas
	mux.Handle("GET /api/kas", authMw(http.HandlerFunc(kasH.ListKas)))
	mux.Handle("GET /api/kas/{id}", authMw(http.HandlerFunc(kasH.GetKas)))
	mux.Handle("POST /api/kas", authMw(http.HandlerFunc(kasH.CreateKas)))
	mux.Handle("PUT /api/kas/{id}", authMw(http.HandlerFunc(kasH.UpdateKas)))
	mux.Handle("DELETE /api/kas/{id}", authMw(http.HandlerFunc(kasH.DeleteKas)))
	mux.Handle("GET /api/kas/{kas_id}/transactions", authMw(http.HandlerFunc(kasH.ListTransactions)))
	mux.Handle("POST /api/kas/{kas_id}/transactions", authMw(http.HandlerFunc(kasH.CreateTransaction)))
	mux.Handle("GET /api/kas-mutations", authMw(http.HandlerFunc(kasH.ListMutations)))
	mux.Handle("POST /api/kas-mutations", authMw(http.HandlerFunc(kasH.CreateMutation)))
	mux.Handle("PUT /api/kas-mutations/{id}/approve", authMw(http.HandlerFunc(kasH.ApproveMutation)))
	mux.Handle("PUT /api/kas-mutations/{id}/reject", authMw(http.HandlerFunc(kasH.RejectMutation)))

	// Pengajuan
	mux.Handle("GET /api/pengajuan", authMw(http.HandlerFunc(pengajuanH.List)))
	mux.Handle("GET /api/pengajuan/{id}", authMw(http.HandlerFunc(pengajuanH.GetByID)))
	mux.Handle("POST /api/pengajuan", authMw(http.HandlerFunc(pengajuanH.Create)))
	mux.Handle("PUT /api/pengajuan/{id}/approve-wilayah", authMw(http.HandlerFunc(pengajuanH.ApproveWilayah)))
	mux.Handle("PUT /api/pengajuan/{id}/approve-pusat", authMw(http.HandlerFunc(pengajuanH.ApprovePusat)))
	mux.Handle("PUT /api/pengajuan/{id}/reject", authMw(http.HandlerFunc(pengajuanH.Reject)))
	mux.Handle("GET /api/pengajuan/{id}/items", authMw(http.HandlerFunc(pengajuanH.ListItems)))
	mux.Handle("POST /api/pengajuan/{id}/items", authMw(http.HandlerFunc(pengajuanH.AddItem)))

	// Penjualan
	mux.Handle("GET /api/penjualan", authMw(http.HandlerFunc(penjualanH.ListPenjualan)))
	mux.Handle("GET /api/penjualan/{id}", authMw(http.HandlerFunc(penjualanH.GetPenjualan)))
	mux.Handle("POST /api/penjualan", authMw(http.HandlerFunc(penjualanH.CreatePenjualan)))
	mux.Handle("PUT /api/penjualan/{id}", authMw(http.HandlerFunc(penjualanH.UpdatePenjualan)))
	mux.Handle("DELETE /api/penjualan/{id}", authMw(http.HandlerFunc(penjualanH.DeletePenjualan)))

	// Tagihan
	mux.Handle("GET /api/tagihan", authMw(http.HandlerFunc(tagihanH.List)))
	mux.Handle("GET /api/tagihan/{id}", authMw(http.HandlerFunc(tagihanH.GetByID)))
	mux.Handle("POST /api/tagihan", authMw(http.HandlerFunc(tagihanH.Create)))
	mux.Handle("PUT /api/tagihan/{id}", authMw(http.HandlerFunc(tagihanH.Update)))
	mux.Handle("PUT /api/tagihan/{id}/paid", authMw(http.HandlerFunc(tagihanH.MarkPaid)))
	mux.Handle("DELETE /api/tagihan/{id}", authMw(http.HandlerFunc(tagihanH.Delete)))

	// Setoran
	mux.Handle("GET /api/setoran", authMw(http.HandlerFunc(setoranH.List)))
	mux.Handle("GET /api/setoran/{id}", authMw(http.HandlerFunc(setoranH.GetByID)))
	mux.Handle("POST /api/setoran", authMw(http.HandlerFunc(setoranH.Create)))
	mux.Handle("PUT /api/setoran/{id}/verify", authMw(http.HandlerFunc(setoranH.Verify)))
	mux.Handle("PUT /api/setoran/{id}/reject", authMw(http.HandlerFunc(setoranH.Reject)))
	mux.Handle("GET /api/setoran/{id}/files", authMw(http.HandlerFunc(setoranH.ListFiles)))
	mux.Handle("POST /api/setoran/{id}/files", authMw(http.HandlerFunc(setoranH.AddFile)))

	// Gudang
	mux.Handle("GET /api/gudang", authMw(http.HandlerFunc(gudangH.List)))
	mux.Handle("GET /api/gudang/{id}", authMw(http.HandlerFunc(gudangH.GetByID)))
	mux.Handle("POST /api/gudang", authMw(http.HandlerFunc(gudangH.Create)))
	mux.Handle("PUT /api/gudang/{id}", authMw(http.HandlerFunc(gudangH.Update)))
	mux.Handle("DELETE /api/gudang/{id}", authMw(http.HandlerFunc(gudangH.Delete)))
	mux.Handle("GET /api/gudang/{gudang_id}/stock", authMw(http.HandlerFunc(gudangH.ListStock)))
	mux.Handle("POST /api/gudang/{gudang_id}/stock", authMw(http.HandlerFunc(gudangH.AddStock)))
	mux.Handle("PUT /api/gudang/{gudang_id}/stock/{stock_id}", authMw(http.HandlerFunc(gudangH.UpdateStock)))
	mux.Handle("DELETE /api/gudang/{gudang_id}/stock/{stock_id}", authMw(http.HandlerFunc(gudangH.DeleteStock)))
	mux.Handle("GET /api/gudang-mutations", authMw(http.HandlerFunc(gudangH.ListMutations)))
	mux.Handle("POST /api/gudang-mutations", authMw(http.HandlerFunc(gudangH.CreateMutation)))
	mux.Handle("PUT /api/gudang-mutations/{id}/approve", authMw(http.HandlerFunc(gudangH.ApproveMutation)))
	mux.Handle("PUT /api/gudang-mutations/{id}/complete", authMw(http.HandlerFunc(gudangH.CompleteMutation)))

	// Penggajian
	mux.Handle("GET /api/penggajian", authMw(http.HandlerFunc(penggajianH.List)))
	mux.Handle("GET /api/penggajian/{id}", authMw(http.HandlerFunc(penggajianH.GetByID)))
	mux.Handle("POST /api/penggajian", authMw(http.HandlerFunc(penggajianH.Create)))
	mux.Handle("POST /api/penggajian/generate-batch", authMw(http.HandlerFunc(penggajianH.GenerateBatch)))
	mux.Handle("PUT /api/penggajian/{id}/approve", authMw(http.HandlerFunc(penggajianH.Approve)))
	mux.Handle("PUT /api/penggajian/{id}/paid", authMw(http.HandlerFunc(penggajianH.MarkPaid)))
	mux.Handle("DELETE /api/penggajian/{id}", authMw(http.HandlerFunc(penggajianH.Delete)))
}
