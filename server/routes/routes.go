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

	adminOnly := []string{"admin_pusat", "admin_wilayah"}
	pusatOnly := []string{"admin_pusat"}
	pusatWilayah := []string{"admin_pusat", "admin_wilayah"}
	headAdmin := []string{"admin_pusat", "admin_wilayah", "head_admin"}
	adminColl := []string{"admin_pusat", "admin_wilayah", "admin_coll"}

	post := func(roles []string, h http.HandlerFunc) http.HandlerFunc {
		return authMw(middleware.Role(roles...)(http.HandlerFunc(h))).ServeHTTP
	}
	put := func(roles []string, h http.HandlerFunc) http.HandlerFunc {
		return authMw(middleware.Role(roles...)(http.HandlerFunc(h))).ServeHTTP
	}
	del := func(roles []string, h http.HandlerFunc) http.HandlerFunc {
		return authMw(middleware.Role(roles...)(http.HandlerFunc(h))).ServeHTTP
	}

	// Public
	mux.HandleFunc("POST /api/auth/login", authH.Login)

	// Auth
	mux.Handle("GET /api/auth/me", authMw(http.HandlerFunc(authH.Me)))

	// ── USERS (Owner & Admin User) ──
	mux.HandleFunc("GET /api/users", post([]string{"owner", "admin_user", "admin_pusat"}, userH.List))
	mux.HandleFunc("GET /api/users/{id}", post([]string{"owner", "admin_user", "admin_pusat"}, userH.GetByID))
	mux.HandleFunc("POST /api/users", post([]string{"owner", "admin_user"}, userH.Create))
	mux.HandleFunc("PUT /api/users/{id}", put([]string{"owner", "admin_user"}, userH.Update))
	mux.HandleFunc("DELETE /api/users/{id}", del([]string{"owner", "admin_user"}, userH.Delete))

	// ── EMPLOYEES ──
	mux.Handle("GET /api/employee-positions", authMw(http.HandlerFunc(empH.ListPositions)))
	mux.Handle("GET /api/employees", authMw(http.HandlerFunc(empH.List)))
	mux.Handle("GET /api/employees/{id}", authMw(http.HandlerFunc(empH.GetByID)))
	mux.HandleFunc("POST /api/employees", post(headAdmin, empH.Create))
	mux.HandleFunc("PUT /api/employees/{id}", put(headAdmin, empH.Update))
	mux.HandleFunc("DELETE /api/employees/{id}", del(pusatOnly, empH.Delete))

	// ── KAS ──
	mux.Handle("GET /api/kas", authMw(http.HandlerFunc(kasH.ListKas)))
	mux.Handle("GET /api/kas/{id}", authMw(http.HandlerFunc(kasH.GetKas)))
	mux.HandleFunc("POST /api/kas", post(pusatOnly, kasH.CreateKas))
	mux.HandleFunc("PUT /api/kas/{id}", put(pusatOnly, kasH.UpdateKas))
	mux.HandleFunc("DELETE /api/kas/{id}", del(pusatOnly, kasH.DeleteKas))
	mux.Handle("GET /api/kas/{kas_id}/transactions", authMw(http.HandlerFunc(kasH.ListTransactions)))
	mux.HandleFunc("POST /api/kas/{kas_id}/transactions", post([]string{"admin_pusat", "admin_wilayah", "head_admin", "admin_coll", "owner"}, kasH.CreateTransaction))
	mux.Handle("GET /api/kas-mutations", authMw(http.HandlerFunc(kasH.ListMutations)))
	mux.HandleFunc("POST /api/kas-mutations", post([]string{"admin_pusat", "admin_wilayah", "owner"}, kasH.CreateMutation))
	mux.HandleFunc("PUT /api/kas-mutations/{id}/approve", put([]string{"admin_pusat", "owner"}, kasH.ApproveMutation))
	mux.HandleFunc("PUT /api/kas-mutations/{id}/reject", put([]string{"admin_pusat", "owner"}, kasH.RejectMutation))

	// ── PENGAJUAN ──
	mux.Handle("GET /api/pengajuan", authMw(http.HandlerFunc(pengajuanH.List)))
	mux.Handle("GET /api/pengajuan/{id}", authMw(http.HandlerFunc(pengajuanH.GetByID)))
	mux.HandleFunc("POST /api/pengajuan", post(headAdmin, pengajuanH.Create))
	mux.HandleFunc("PUT /api/pengajuan/{id}/approve-wilayah", put(adminOnly, pengajuanH.ApproveWilayah))
	mux.HandleFunc("PUT /api/pengajuan/{id}/approve-pusat", put(pusatOnly, pengajuanH.ApprovePusat))
	mux.HandleFunc("PUT /api/pengajuan/{id}/approve-owner", put([]string{"owner", "admin_pusat"}, pengajuanH.ApproveOwner))
	mux.HandleFunc("PUT /api/pengajuan/{id}/reject", put(adminOnly, pengajuanH.Reject))
	mux.Handle("GET /api/pengajuan/{id}/items", authMw(http.HandlerFunc(pengajuanH.ListItems)))
	mux.HandleFunc("POST /api/pengajuan/{id}/items", post(headAdmin, pengajuanH.AddItem))

	// ── PENJUALAN ──
	mux.Handle("GET /api/penjualan", authMw(http.HandlerFunc(penjualanH.ListPenjualan)))
	mux.Handle("GET /api/penjualan/{id}", authMw(http.HandlerFunc(penjualanH.GetPenjualan)))
	mux.HandleFunc("POST /api/penjualan", post(headAdmin, penjualanH.CreatePenjualan))
	mux.HandleFunc("PUT /api/penjualan/{id}", put(headAdmin, penjualanH.UpdatePenjualan))
	mux.HandleFunc("DELETE /api/penjualan/{id}", del(adminOnly, penjualanH.DeletePenjualan))

	// ── TAGIHAN ──
	mux.Handle("GET /api/tagihan", authMw(http.HandlerFunc(tagihanH.List)))
	mux.Handle("GET /api/tagihan/{id}", authMw(http.HandlerFunc(tagihanH.GetByID)))
	mux.HandleFunc("POST /api/tagihan", post(adminColl, tagihanH.Create))
	mux.HandleFunc("PUT /api/tagihan/{id}", put(adminColl, tagihanH.Update))
	mux.HandleFunc("PUT /api/tagihan/{id}/paid", put(adminColl, tagihanH.MarkPaid))
	mux.HandleFunc("DELETE /api/tagihan/{id}", del(adminOnly, tagihanH.Delete))

	// ── SETORAN ──
	mux.Handle("GET /api/setoran", authMw(http.HandlerFunc(setoranH.List)))
	mux.Handle("GET /api/setoran/{id}", authMw(http.HandlerFunc(setoranH.GetByID)))
	mux.HandleFunc("POST /api/setoran", post(headAdmin, setoranH.Create))
	mux.HandleFunc("PUT /api/setoran/{id}/verify", put(pusatWilayah, setoranH.Verify))
	mux.HandleFunc("PUT /api/setoran/{id}/reject", put(pusatWilayah, setoranH.Reject))
	mux.Handle("GET /api/setoran/{id}/files", authMw(http.HandlerFunc(setoranH.ListFiles)))
	mux.HandleFunc("POST /api/setoran/{id}/files", post(headAdmin, setoranH.AddFile))

	// ── GUDANG ──
	mux.Handle("GET /api/gudang", authMw(http.HandlerFunc(gudangH.List)))
	mux.Handle("GET /api/gudang/{id}", authMw(http.HandlerFunc(gudangH.GetByID)))
	mux.HandleFunc("POST /api/gudang", post(pusatOnly, gudangH.Create))
	mux.HandleFunc("PUT /api/gudang/{id}", put(pusatOnly, gudangH.Update))
	mux.HandleFunc("DELETE /api/gudang/{id}", del(pusatOnly, gudangH.Delete))
	mux.Handle("GET /api/gudang/{gudang_id}/stock", authMw(http.HandlerFunc(gudangH.ListStock)))
	mux.HandleFunc("POST /api/gudang/{gudang_id}/stock", post(headAdmin, gudangH.AddStock))
	mux.HandleFunc("PUT /api/gudang/{gudang_id}/stock/{stock_id}", put(headAdmin, gudangH.UpdateStock))
	mux.HandleFunc("DELETE /api/gudang/{gudang_id}/stock/{stock_id}", del(adminOnly, gudangH.DeleteStock))
	mux.Handle("GET /api/gudang-mutations", authMw(http.HandlerFunc(gudangH.ListMutations)))
	mux.HandleFunc("POST /api/gudang-mutations", post(pusatWilayah, gudangH.CreateMutation))
	mux.HandleFunc("PUT /api/gudang-mutations/{id}/approve", put(pusatOnly, gudangH.ApproveMutation))
	mux.HandleFunc("PUT /api/gudang-mutations/{id}/complete", put(pusatWilayah, gudangH.CompleteMutation))

	// ── PENGGAJIAN ──
	mux.Handle("GET /api/penggajian", authMw(http.HandlerFunc(penggajianH.List)))
	mux.Handle("GET /api/penggajian/{id}", authMw(http.HandlerFunc(penggajianH.GetByID)))
	mux.HandleFunc("POST /api/penggajian", post(headAdmin, penggajianH.Create))
	mux.HandleFunc("POST /api/penggajian/generate-batch", post(pusatOnly, penggajianH.GenerateBatch))
	mux.HandleFunc("PUT /api/penggajian/{id}/approve", put(pusatWilayah, penggajianH.Approve))
	mux.HandleFunc("PUT /api/penggajian/{id}/paid", put(pusatOnly, penggajianH.MarkPaid))
	mux.HandleFunc("DELETE /api/penggajian/{id}", del(adminOnly, penggajianH.Delete))
}
