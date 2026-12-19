package services

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"strings"
	"time"
)

type GeoIPInfo struct {
	Country string
	Region  string
	City    string
}

type IPInfoResponse struct {
	IP       string `json:"ip"`
	City     string `json:"city"`
	Region   string `json:"region"`
	Country  string `json:"country"`
	Loc      string `json:"loc"`
	Org      string `json:"org"`
	Timezone string `json:"timezone"`
}

// GetGeoIP retrieves geographic information for an IP address
func GetGeoIP(ipAddress string) GeoIPInfo {
	info := GeoIPInfo{
		Country: "Unknown",
		Region:  "Unknown",
		City:    "Unknown",
	}

	// Skip for local/private IPs
	if isPrivateIP(ipAddress) {
		info.Country = "Local"
		info.Region = "Local"
		info.City = "Local"
		return info
	}

	var country, region, city string
	var ok bool
	if strings.EqualFold(strings.TrimSpace(os.Getenv("GEOIP_PROVIDER")), "internetdata") {
		country, region, city, ok = lookupInternetData(ipAddress, strings.TrimSpace(os.Getenv("INTERNETDATA_API_KEY")))
	} else {
		country, region, city, ok = lookupIPInfo(ipAddress)
	}
	if !ok {
		return info
	}

	// Map the response to our structure
	info.Country = cleanString(country)
	info.Region = cleanString(region)
	info.City = cleanString(city)

	// Fallback for empty fields
	if info.Country == "" {
		info.Country = "Unknown"
	}
	if info.Region == "" {
		info.Region = "Unknown"
	}
	if info.City == "" {
		info.City = "Unknown"
	}

	return info
}

var geoHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
}

// lookupIPInfo calls IPinfo.io (free tier allows 50k requests/month)
func lookupIPInfo(ipAddress string) (country, region, city string, ok bool) {
	url := fmt.Sprintf("https://ipinfo.io/%s/json", ipAddress)

	resp, err := geoHTTPClient.Get(url)
	if err != nil {
		return "", "", "", false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", "", false
	}

	var ipInfo IPInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&ipInfo); err != nil {
		return "", "", "", false
	}
	return ipInfo.Country, ipInfo.Region, ipInfo.City, true
}

var internetDataBaseURL = "https://api.internetdata.io/"

type internetDataResponse struct {
	Location struct {
		Country string `json:"country"`
		Region  string `json:"region"`
		City    string `json:"city"`
	} `json:"location"`
}

// lookupInternetData calls InternetData: the country without a key, the region and city with one
func lookupInternetData(ipAddress, apiKey string) (country, region, city string, ok bool) {
	req, err := http.NewRequest(http.MethodGet, internetDataBaseURL+neturl.PathEscape(ipAddress), nil)
	if err != nil {
		return "", "", "", false
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := geoHTTPClient.Do(req)
	if err != nil {
		return "", "", "", false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", "", false
	}

	var data internetDataResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", "", false
	}
	return data.Location.Country, data.Location.Region, data.Location.City, true
}

// GetCountryName returns full country name from country code
func GetCountryName(countryCode string) string {
	countryNames := map[string]string{
		"CN": "China",
		"US": "United States",
		"JP": "Japan",
		"KR": "South Korea",
		"GB": "United Kingdom",
		"DE": "Germany",
		"FR": "France",
		"CA": "Canada",
		"AU": "Australia",
		"IN": "India",
		"BR": "Brazil",
		"RU": "Russia",
		"IT": "Italy",
		"ES": "Spain",
		"NL": "Netherlands",
		"SE": "Sweden",
		"CH": "Switzerland",
		"SG": "Singapore",
		"HK": "Hong Kong",
		"TW": "Taiwan",
		"TH": "Thailand",
		"MY": "Malaysia",
		"ID": "Indonesia",
		"PH": "Philippines",
		"VN": "Vietnam",
	}

	if name, exists := countryNames[strings.ToUpper(countryCode)]; exists {
		return name
	}
	return countryCode
}

// isPrivateIP checks if an IP address is private/local
func isPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return true
	}

	// Check for loopback
	if ip.IsLoopback() {
		return true
	}

	// Check for private IP ranges
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16", // Link-local
		"::1/128",        // IPv6 loopback
		"fc00::/7",       // IPv6 unique local
		"fe80::/10",      // IPv6 link-local
	}

	for _, rangeStr := range privateRanges {
		_, cidr, err := net.ParseCIDR(rangeStr)
		if err != nil {
			continue
		}
		if cidr.Contains(ip) {
			return true
		}
	}

	return false
}

// cleanString removes unwanted characters and trims whitespace
func cleanString(s string) string {
	s = strings.TrimSpace(s)
	// Remove any potential HTML entities or special characters
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	return s
}

// GetGeoIPWithCache retrieves geographic information with basic caching
// In a production environment, you might want to use Redis or similar
var geoCache = make(map[string]GeoIPInfo)
var cacheTimestamp = make(map[string]time.Time)

func GetGeoIPWithCache(ipAddress string) GeoIPInfo {
	// Check cache first (cache for 24 hours)
	if cachedInfo, exists := geoCache[ipAddress]; exists {
		if time.Since(cacheTimestamp[ipAddress]) < 24*time.Hour {
			return cachedInfo
		}
		// Remove expired cache entry
		delete(geoCache, ipAddress)
		delete(cacheTimestamp, ipAddress)
	}

	// Get fresh data
	info := GetGeoIP(ipAddress)

	// Cache the result
	geoCache[ipAddress] = info
	cacheTimestamp[ipAddress] = time.Now()

	return info
}
