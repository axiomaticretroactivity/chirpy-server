package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	"github.com/axiomaticretroactivity/chirpy-server/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("could not load .env file. server not started")
		return
	}

	apiCfg := apiConfig{}
	mux := http.NewServeMux()

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Println("could not connect to database. server not started")
		return
	}
	apiCfg.dbQueries = database.New(db)

	apiCfg.secret = os.Getenv("SECRET")
	apiCfg.platform = os.Getenv("PLATFORM")
	apiCfg.polkaKey = os.Getenv("POLKA_KEY")

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", apiCfg.handlerReadiness)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.Handle("POST /api/chirps", apiCfg.middlewareLoggedIn(http.HandlerFunc(apiCfg.handlerCreateChirp)))
	mux.HandleFunc("GET /api/chirps/{id}", apiCfg.handlerGetChirp)
	mux.Handle("DELETE /api/chirps/{id}", apiCfg.middlewareLoggedIn(http.HandlerFunc(apiCfg.handlerDeleteChirp)))
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetAllChirps)
	mux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	mux.Handle("PUT /api/users", apiCfg.middlewareLoggedIn(http.HandlerFunc(apiCfg.handlerUpdateUser)))
	mux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	mux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerUpgradeUser)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	server.ListenAndServe()
}
