package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type ClusterInfo struct {
	IsLeader   bool   `json:"is_leader"`
	LeaderAddr string `json:"leader_addr"`
	NodeID     string `json:"node_id"`
}

type ProxyService struct {
	backendNodes []string
	leaderAddr   string
	leaderLock   sync.RWMutex
	client       *http.Client
}

func NewProxyService(nodes []string) *ProxyService {
	ps := &ProxyService{
		backendNodes: nodes,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	go ps.leaderDiscoveryLoop()
	return ps
}

func parseNodes(nodes string) []string {
	var result []string
	for _, n := range strings.Split(nodes, ",") {
		if trimmed := strings.TrimSpace(n); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func (ps *ProxyService) discoverLeader() string {
	for _, node := range ps.backendNodes {
		resp, err := ps.client.Get(fmt.Sprintf("http://%s/cluster/info", node))
		if err != nil {
			log.Printf("Proxy: Failed to connect to %s: %v", node, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Printf("Proxy: %s returned %d", node, resp.StatusCode)
			continue
		}

		var info ClusterInfo
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			log.Printf("Proxy: Failed to decode cluster info from %s: %v", node, err)
			continue
		}

		log.Printf("Proxy: Node %s cluster info: is_leader=%v, leader_addr=%s", node, info.IsLeader, info.LeaderAddr)

		if info.IsLeader && info.LeaderAddr != "" {
			return info.LeaderAddr
		}
	}
	return ""
}

func (ps *ProxyService) leaderDiscoveryLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if leader := ps.discoverLeader(); leader != "" {
			ps.leaderLock.Lock()
			if ps.leaderAddr != leader {
				log.Printf("Proxy: Leader discovered: %s", leader)
			}
			ps.leaderAddr = leader
			ps.leaderLock.Unlock()
		}
	}
}

func (ps *ProxyService) getLeaderAddr() string {
	ps.leaderLock.RLock()
	defer ps.leaderLock.RUnlock()
	return ps.leaderAddr
}

func (ps *ProxyService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if path == "/proxy/health" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
		w.WriteHeader(http.StatusOK)
		return
	}

	var target string

	if strings.HasPrefix(path, "/api/") || path == "/cluster/info" ||
		strings.HasPrefix(path, "/replication/") || strings.HasPrefix(path, "/election/") {

		ps.leaderLock.RLock()
		leader := ps.leaderAddr
		ps.leaderLock.RUnlock()

		if leader != "" {
			target = fmt.Sprintf("http://%s%s", leader, path)
		} else {
			target = fmt.Sprintf("http://%s%s", ps.backendNodes[0], path)
		}
	} else if strings.HasPrefix(path, "/stream/") || strings.HasPrefix(path, "/thumbnail/") {
		ps.leaderLock.RLock()
		leader := ps.leaderAddr
		ps.leaderLock.RUnlock()

		if leader != "" {
			target = fmt.Sprintf("http://%s%s", leader, path)
		} else {
			found := false
			for _, node := range ps.backendNodes {
				testTarget := fmt.Sprintf("http://%s%s", node, path)
				if resp, err := ps.client.Head(testTarget); err == nil {
					resp.Body.Close()
					target = testTarget
					found = true
					break
				}
			}
			if !found {
				target = fmt.Sprintf("http://%s%s", ps.backendNodes[0], path)
			}
		}
	} else {
		ps.leaderLock.RLock()
		leader := ps.leaderAddr
		ps.leaderLock.RUnlock()

		if leader != "" {
			target = fmt.Sprintf("http://%s%s", leader, path)
		} else {
			target = fmt.Sprintf("http://%s%s", ps.backendNodes[0], path)
		}
	}

	log.Printf("Proxy: %s %s -> %s", r.Method, path, target)

	ps.client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	fullTarget := target
	if r.URL.RawQuery != "" {
		fullTarget = target + "?" + r.URL.RawQuery
	}

	req, err := http.NewRequest(r.Method, fullTarget, r.Body)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	for key, values := range r.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	resp, err := ps.client.Do(req)
	if err != nil {
		log.Printf("Proxy: Error forwarding to %s: %v", fullTarget, err)
		http.Error(w, "Backend unavailable", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	log.Printf("Proxy: Got response from %s: %d", target, resp.StatusCode)

	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}
	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	}
	if w.Header().Get("Access-Control-Allow-Headers") == "" {
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func main() {
	mode := os.Getenv("MODE")

	var nodesStr string
	if mode == "REMOTE" {
		nodesStr = os.Getenv("BACKEND_NODES")
		if nodesStr == "" {
			log.Fatal("MODE=REMOTE requires BACKEND_NODES env var")
		}
	} else {
		nodesStr = "127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083"
	}

log.Printf("Proxy: Running in %s mode", mode)

	nodes := parseNodes(nodesStr)
	log.Printf("Proxy: Backend nodes: %v", nodes)

	proxyPort := os.Getenv("PROXY_PORT")
	if proxyPort == "" {
		proxyPort = "8090"
	}

	ps := NewProxyService(nodes)

	log.Printf("Proxy: Starting on port %s", proxyPort)
	log.Printf("Proxy: Frontend should connect to http://localhost:%s", proxyPort)

	handler := http.HandlerFunc(ps.ServeHTTP)
	log.Fatal(http.ListenAndServe(":"+proxyPort, handler))
}
