package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var validActorTypes = map[string]bool{
	"主演":    true,
	"配角":    true,
	"龙套":    true,
	"技术人员": true,
}

var validPlayTypes = map[string]bool{
	"话剧":   true,
	"音乐剧": true,
	"喜剧":   true,
	"悲剧":   true,
	"儿童剧": true,
}

func isValidActorType(t string) bool {
	return validActorTypes[t]
}

func isValidPlayType(t string) bool {
	return validPlayTypes[t]
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func parseBody(r io.Reader, v interface{}) error {
	return json.NewDecoder(r).Decode(v)
}

func getIDFromURL(path string) (int64, error) {
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return 0, nil
	}
	return strconv.ParseInt(parts[len(parts)-1], 10, 64)
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	wd, _ := os.Getwd()
	indexPath := filepath.Join(wd, "index.html")
	content, err := os.ReadFile(indexPath)
	if err != nil {
		http.Error(w, "index.html not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(content)
}

func actorHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		actors, err := ListActors()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, actors)
	case "POST":
		var a Actor
		if err := parseBody(r.Body, &a); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if a.StageName == "" || a.RealName == "" || a.JoinDate == "" || a.Type == "" {
			writeError(w, http.StatusBadRequest, "all fields are required")
			return
		}
		if !isValidActorType(a.Type) {
			writeError(w, http.StatusBadRequest, "invalid actor type, must be one of: 主演, 配角, 龙套, 技术人员")
			return
		}
		if err := AddActor(&a); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, a)
	case "DELETE":
		id, err := getIDFromURL(r.URL.Path)
		if err != nil || id == 0 {
			writeError(w, http.StatusBadRequest, "invalid actor id")
			return
		}
		if err := DeleteActor(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func playHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		plays, err := ListPlays()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, plays)
	case "POST":
		var p Play
		if err := parseBody(r.Body, &p); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if p.Title == "" || p.Type == "" || p.Writer == "" {
			writeError(w, http.StatusBadRequest, "title, type and writer are required")
			return
		}
		if !isValidPlayType(p.Type) {
			writeError(w, http.StatusBadRequest, "invalid play type, must be one of: 话剧, 音乐剧, 喜剧, 悲剧, 儿童剧")
			return
		}
		if p.Characters == nil {
			p.Characters = []string{}
		}
		if err := AddPlay(&p); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, p)
	case "DELETE":
		id, err := getIDFromURL(r.URL.Path)
		if err != nil || id == 0 {
			writeError(w, http.StatusBadRequest, "invalid play id")
			return
		}
		if err := DeletePlay(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func rehearsalHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		rehearsals, err := ListRehearsals()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, rehearsals)
	case "POST":
		var rh Rehearsal
		if err := parseBody(r.Body, &rh); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if rh.PlayID == 0 || rh.Date == "" || rh.Duration <= 0 {
			writeError(w, http.StatusBadRequest, "play_id, date and duration are required")
			return
		}
		if rh.Attendees == nil {
			rh.Attendees = []int64{}
		}
		if err := AddRehearsal(&rh); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, rh)
	case "DELETE":
		id, err := getIDFromURL(r.URL.Path)
		if err != nil || id == 0 {
			writeError(w, http.StatusBadRequest, "invalid rehearsal id")
			return
		}
		if err := DeleteRehearsal(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func performanceHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		performances, err := ListPerformances()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, performances)
	case "POST":
		var p Performance
		if err := parseBody(r.Body, &p); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if p.PlayID == 0 || p.Date == "" || p.Venue == "" {
			writeError(w, http.StatusBadRequest, "play_id, date and venue are required")
			return
		}
		if p.BoxOffice < 0 {
			writeError(w, http.StatusBadRequest, "box_office must be a non-negative integer")
			return
		}
		if p.Cast == nil {
			p.Cast = []int64{}
		}
		if err := AddPerformance(&p); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, p)
	case "DELETE":
		id, err := getIDFromURL(r.URL.Path)
		if err != nil || id == 0 {
			writeError(w, http.StatusBadRequest, "invalid performance id")
			return
		}
		if err := DeletePerformance(id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func attendanceHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	actorIDStr := r.URL.Query().Get("actor_id")
	if actorIDStr == "" {
		writeError(w, http.StatusBadRequest, "actor_id query parameter is required")
		return
	}

	actorID, err := strconv.ParseInt(actorIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid actor_id")
		return
	}

	rate, err := GetAttendanceRate(actorID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if rate.Total == 0 {
		writeJSON(w, map[string]interface{}{
			"actor_id":   rate.ActorID,
			"actor_name": rate.ActorName,
			"total":      0,
			"present":    0,
			"rate":       0,
			"message":    "暂无排练记录",
		})
		return
	}

	writeJSON(w, rate)
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next(w, r)
	}
}

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", loggingMiddleware(serveIndex))
	mux.HandleFunc("/api/actors", loggingMiddleware(actorHandler))
	mux.HandleFunc("/api/actors/", loggingMiddleware(actorHandler))
	mux.HandleFunc("/api/plays", loggingMiddleware(playHandler))
	mux.HandleFunc("/api/plays/", loggingMiddleware(playHandler))
	mux.HandleFunc("/api/rehearsals", loggingMiddleware(rehearsalHandler))
	mux.HandleFunc("/api/rehearsals/", loggingMiddleware(rehearsalHandler))
	mux.HandleFunc("/api/performances", loggingMiddleware(performanceHandler))
	mux.HandleFunc("/api/performances/", loggingMiddleware(performanceHandler))
	mux.HandleFunc("/api/attendance", loggingMiddleware(attendanceHandler))

	return mux
}
