package main

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var db *sql.DB
var jwtSecret = []byte("templatevault-super-secret-key-2024")

// ---- Models ----

type User struct {
	ID          int       `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	IsActive    int       `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type Category struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
}

type Product struct {
	ID               int     `json:"id"`
	CategoryID       int     `json:"category_id"`
	Name             string  `json:"name"`
	Slug             string  `json:"slug"`
	Description      string  `json:"description"`
	ShortDescription string  `json:"short_description"`
	Price            float64 `json:"price"`
	OriginalPrice    float64 `json:"original_price"`
	PreviewImageURL  string  `json:"preview_image_url"`
	Tags             string  `json:"tags"`
	Features         string  `json:"features"`
	TechStack        string  `json:"tech_stack"`
	IsFeatured       int     `json:"is_featured"`
	IsNew            int     `json:"is_new"`
	Rating           float64 `json:"rating"`
	RatingCount      int     `json:"rating_count"`
	DownloadCount    int     `json:"download_count"`
}

type ProductWithCategory struct {
	Product
	CategoryName string `json:"category_name"`
	CategorySlug string `json:"category_slug"`
}

type CartItem struct {
	ID              int     `json:"id"`
	UserID          int     `json:"user_id"`
	ProductID       int     `json:"product_id"`
	Quantity        int     `json:"quantity"`
	ProductName     string  `json:"product_name"`
	ProductSlug     string  `json:"product_slug"`
	ProductPrice    float64 `json:"product_price"`
	PreviewImageURL string  `json:"preview_image_url"`
}

type Order struct {
	ID            int       `json:"id"`
	OrderNumber   string    `json:"order_number"`
	UserID        int       `json:"user_id"`
	CustomerName  string    `json:"customer_name"`
	CustomerEmail string    `json:"customer_email"`
	TotalAmount   float64   `json:"total_amount"`
	PaymentMethod string    `json:"payment_method"`
	PaymentStatus string    `json:"payment_status"`
	OrderStatus   string    `json:"order_status"`
	CreatedAt     time.Time `json:"created_at"`
}

type OrderItem struct {
	ID            int     `json:"id"`
	OrderID       int     `json:"order_id"`
	ProductID     int     `json:"product_id"`
	ProductName   string  `json:"product_name"`
	ProductPrice  float64 `json:"product_price"`
	Quantity      int     `json:"quantity"`
	DownloadToken string  `json:"download_token"`
}

type OrderWithItems struct {
	Order
	Items []OrderItem `json:"items"`
}

// ---- JWT Helpers ----

type Claims struct {
	UserID int    `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func generateToken(userID int, role string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func adminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// ---- Helpers ----

func generateSlug(name string) string {
	slug := strings.ToLower(name)
	re := regexp.MustCompile(`[^a-z0-9\s-]`)
	slug = re.ReplaceAllString(slug, "")
	slug = strings.ReplaceAll(slug, " ", "-")
	re2 := regexp.MustCompile(`-+`)
	slug = re2.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	return slug
}

func generateOrderNumber() string {
	tnow := time.Now().Format("200601")
	n, _ := rand.Int(rand.Reader, big.NewInt(90000))
	return fmt.Sprintf("TV-%s-%05d", tnow, n.Int64()+10000)
}

func generateDownloadToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// ---- Database Setup ----

func initDB() error {
	var err error
	db, err = sql.Open("sqlite", "/root/template-marketplace/database.db")
	if err != nil {
		return err
	}

	schema := `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT UNIQUE,
	email TEXT UNIQUE,
	password_hash TEXT,
	display_name TEXT,
	role TEXT DEFAULT 'customer',
	is_active INTEGER DEFAULT 1,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS categories (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	slug TEXT UNIQUE,
	icon TEXT,
	sort_order INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS products (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	category_id INTEGER,
	name TEXT,
	slug TEXT UNIQUE,
	description TEXT,
	short_description TEXT,
	price REAL,
	original_price REAL,
	preview_image_url TEXT,
	tags TEXT,
	features TEXT,
	tech_stack TEXT,
	is_featured INTEGER DEFAULT 0,
	is_new INTEGER DEFAULT 0,
	rating REAL DEFAULT 5.0,
	rating_count INTEGER DEFAULT 0,
	download_count INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS cart_items (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER,
	product_id INTEGER,
	quantity INTEGER DEFAULT 1
);
CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_number TEXT UNIQUE,
	user_id INTEGER,
	customer_name TEXT,
	customer_email TEXT,
	total_amount REAL,
	payment_method TEXT DEFAULT 'promptpay',
	payment_status TEXT DEFAULT 'pending',
	order_status TEXT DEFAULT 'pending',
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS order_items (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER,
	product_id INTEGER,
	product_name TEXT,
	product_price REAL,
	quantity INTEGER,
	download_token TEXT
);
`
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	return nil
}

func seedData() error {
	// Seed categories
	categories := []Category{
		{Name: "SaaS Landing", Slug: "saas-landing", Icon: "rocket", SortOrder: 1},
		{Name: "Admin Dashboard", Slug: "admin-dashboard", Icon: "layout", SortOrder: 2},
		{Name: "Portfolio", Slug: "portfolio", Icon: "image", SortOrder: 3},
		{Name: "E-Commerce", Slug: "e-commerce", Icon: "shopping-cart", SortOrder: 4},
		{Name: "AI Interface", Slug: "ai-interface", Icon: "cpu", SortOrder: 5},
	}
	for _, cat := range categories {
		_, err := db.Exec(`INSERT OR IGNORE INTO categories (name, slug, icon, sort_order) VALUES (?, ?, ?, ?)`, cat.Name, cat.Slug, cat.Icon, cat.SortOrder)
		if err != nil {
			return err
		}
	}

	// Seed admin user
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT OR IGNORE INTO users (username, email, password_hash, display_name, role) VALUES (?, ?, ?, ?, ?)`,
		"admin", "admin@templatevault.com", string(hash), "Admin", "admin")
	if err != nil {
		return err
	}

	// Seed demo user with demo orders
	demoHash, err := bcrypt.GenerateFromPassword([]byte("demo123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := db.Exec(`INSERT OR IGNORE INTO users (username, email, password_hash, display_name, role, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		"demo", "demo@templatevault.com", string(demoHash), "Demo User", "customer", "2026-01-15T08:00:00Z")
	if err != nil {
		return err
	}
	demoID, _ := res.LastInsertId()
	if demoID == 0 {
		var existingID int
		db.QueryRow(`SELECT id FROM users WHERE username = ?`, "demo").Scan(&existingID)
		demoID = int64(existingID)
	}

	// Seed demo orders for demo user
	if demoID > 0 {
		demoOrders := []struct {
			Number   string
			Total    float64
			Status   string
			Items    []struct{ Name string; Price float64; Qty int }
		}{
			{Number: "TV-202601-00001", Total: 4180, Status: "paid", Items: []struct{ Name string; Price float64; Qty int }{{"Nexus SaaS Landing", 1690, 1}, {"Orbit Admin Dashboard", 2490, 1}}},
			{Number: "TV-202602-00002", Total: 3290, Status: "paid", Items: []struct{ Name string; Price float64; Qty int }{{"Aurora Portfolio", 3290, 1}}},
			{Number: "TV-202603-00003", Total: 1890, Status: "paid", Items: []struct{ Name string; Price float64; Qty int }{{"Neural AI Interface", 1890, 1}}},
			{Number: "TV-202604-00004", Total: 6680, Status: "pending", Items: []struct{ Name string; Price float64; Qty int }{{"Shopify Pro E-Commerce", 3490, 1}, {"Marketplace Pro", 3690, 1}}},
			{Number: "TV-202605-00005", Total: 5380, Status: "paid", Items: []struct{ Name string; Price float64; Qty int }{{"Vertex CRM Dashboard", 4490, 1}, {"Prompt AI Studio", 1990, 1}}},
		}
		for _, o := range demoOrders {
			res, err := db.Exec(`INSERT OR IGNORE INTO orders (order_number, user_id, customer_name, customer_email, total_amount, payment_status, order_status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				o.Number, demoID, "Demo User", "demo@templatevault.com", o.Total, o.Status, map[string]string{"paid": "completed", "pending": "pending"}[o.Status], "2026-"+o.Number[3:5]+"-"+o.Number[5:7]+"T10:00:00Z")
			if err == nil {
				orderID, _ := res.LastInsertId()
				if orderID == 0 {
					var oid int
					db.QueryRow(`SELECT id FROM orders WHERE order_number = ?`, o.Number).Scan(&oid)
					orderID = int64(oid)
				}
				if orderID > 0 {
					for _, item := range o.Items {
						token := generateDownloadToken()
						db.Exec(`INSERT OR IGNORE INTO order_items (order_id, product_id, product_name, product_price, quantity, download_token) VALUES (?, ?, ?, ?, ?, ?)`,
							orderID, 1, item.Name, item.Price, item.Qty, token)
					}
				}
			}
		}
	}

	// Ensure demo has at least 1 pending order
	db.Exec(`UPDATE orders SET payment_status = 'pending', order_status = 'pending' WHERE order_number = 'TV-202604-00004' AND user_id = ?`, demoID)
	products := []struct {
		Name             string
		CategoryID       int
		Description      string
		ShortDescription string
		Price            float64
		OriginalPrice    float64
		PreviewImageURL  string
		Tags             string
		Features         string
		TechStack        string
		IsFeatured       int
		IsNew            int
	}{
		{
			Name: "Nexus SaaS Landing", CategoryID: 1,
			Description:      "A modern, conversion-focused landing page template for SaaS products.",
			ShortDescription: "Modern SaaS landing page with high conversion design.",
			Price: 1690, OriginalPrice: 3380,
			PreviewImageURL: "https://images.unsplash.com/photo-1460925895917-afdab827c52f",
			Tags:      `["saas","landing","modern"]`,
			Features:  `["Responsive Design","Dark Mode","50+ Components","Analytics Ready","A/B Tested"]`,
			TechStack: `["React","Next.js","Tailwind CSS","TypeScript"]`,
			IsFeatured: 1, IsNew: 0,
		},
		{
			Name: "Orbit Admin Dashboard", CategoryID: 2,
			Description:      "Comprehensive admin dashboard with analytics, tables, and charts.",
			ShortDescription: "Full-featured admin dashboard with data visualization.",
			Price: 2490, OriginalPrice: 4980,
			PreviewImageURL: "https://images.unsplash.com/photo-1551288049-bebda4e38f71",
			Tags:      `["admin","dashboard","analytics"]`,
			Features:  `["Data Tables","Chart Library","Role Management","Real-time Updates","Export Reports"]`,
			TechStack: `["Vue.js","Vite","Chart.js","Pinia"]`,
			IsFeatured: 1, IsNew: 0,
		},
		{
			Name: "Aurora Portfolio", CategoryID: 3,
			Description:      "Minimalist portfolio template for creatives and developers.",
			ShortDescription: "Clean minimalist portfolio for creative professionals.",
			Price: 3290, OriginalPrice: 6580,
			PreviewImageURL: "https://images.unsplash.com/photo-1507238691740-187a5b1d37b8",
			Tags:      `["portfolio","minimal","creative"]`,
			Features:  `["Project Gallery","Blog Section","Contact Form","SEO Optimized","Fast Loading"]`,
			TechStack: `["Astro","Tailwind CSS","MDX"]`,
			IsFeatured: 0, IsNew: 1,
		},
		{
			Name: "Shopify Pro E-Commerce", CategoryID: 4,
			Description:      "Full e-commerce template with cart, checkout, and product pages.",
			ShortDescription: "Complete e-commerce solution with modern UX.",
			Price: 3490, OriginalPrice: 6980,
			PreviewImageURL: "https://images.unsplash.com/photo-1472851294608-415522f96319",
			Tags:      `["ecommerce","shop","retail"]`,
			Features:  `["Product Filters","Wishlist","Cart System","Checkout Flow","Order Tracking"]`,
			TechStack: `["Next.js","Stripe","Prisma","PostgreSQL"]`,
			IsFeatured: 0, IsNew: 0,
		},
		{
			Name: "Neural AI Interface", CategoryID: 5,
			Description:      "Sleek AI chat and generation interface template.",
			ShortDescription: "Modern AI chat interface with streaming support.",
			Price: 1890, OriginalPrice: 3780,
			PreviewImageURL: "https://images.unsplash.com/photo-1677442136019-21780ecad995",
			Tags:      `["ai","chat","interface"]`,
			Features:  `["Streaming UI","Chat History","Markdown Support","Code Highlighting","Dark Mode"]`,
			TechStack: `["React","TypeScript","OpenAI API","Tailwind CSS"]`,
			IsFeatured: 1, IsNew: 1,
		},
		{
			Name: "Vertex CRM Dashboard", CategoryID: 2,
			Description:      "Customer relationship management dashboard with pipelines and tasks.",
			ShortDescription: "CRM dashboard with sales pipeline and task management.",
			Price: 4490, OriginalPrice: 8980,
			PreviewImageURL: "https://images.unsplash.com/photo-1553877522-43269d4ea984",
			Tags:      `["crm","dashboard","sales"]`,
			Features:  `["Sales Pipeline","Task Board","Contact Manager","Email Integration","Reporting"]`,
			TechStack: `["React","Redux","Material UI","Node.js"]`,
			IsFeatured: 0, IsNew: 0,
		},
		{
			Name: "Zenith Landing Page", CategoryID: 1,
			Description:      "High-conversion landing page with animations and micro-interactions.",
			ShortDescription: "Animated landing page with micro-interactions.",
			Price: 2190, OriginalPrice: 4380,
			PreviewImageURL: "https://images.unsplash.com/photo-1499951360447-b19be8fe80f5",
			Tags:      `["landing","animation","saas"]`,
			Features:  `["GSAP Animations","Micro-interactions","Split Testing","Fast Load","Accessible"]`,
			TechStack: `["Next.js","GSAP","Tailwind CSS","Framer Motion"]`,
			IsFeatured: 0, IsNew: 0,
		},
		{
			Name: "Canvas Creative Portfolio", CategoryID: 3,
			Description:      "Bold creative portfolio with WebGL effects and smooth scrolling.",
			ShortDescription: "Bold portfolio with WebGL effects and smooth scroll.",
			Price: 2890, OriginalPrice: 5780,
			PreviewImageURL: "https://images.unsplash.com/photo-1542744094-24638eff58bb",
			Tags:      `["portfolio","webgl","creative"]`,
			Features:  `["WebGL Effects","Smooth Scroll","Cursor Effects","Page Transitions","Gallery"]`,
			TechStack: `["Three.js","GSAP","Lenis","Vite"]`,
			IsFeatured: 0, IsNew: 0,
		},
		{
			Name: "Marketplace Pro", CategoryID: 4,
			Description:      "Multi-vendor marketplace template with seller dashboards.",
			ShortDescription: "Multi-vendor marketplace with seller tools.",
			Price: 3690, OriginalPrice: 7380,
			PreviewImageURL: "https://images.unsplash.com/photo-1556742049-0cfed4f6a45d",
			Tags:      `["marketplace","multi-vendor","shop"]`,
			Features:  `["Vendor Dashboard","Commission System","Reviews","Messaging","Analytics"]`,
			TechStack: `["Next.js","Supabase","Stripe Connect","Tailwind CSS"]`,
			IsFeatured: 0, IsNew: 0,
		},
		{
			Name: "Prompt AI Studio", CategoryID: 5,
			Description:      "AI prompt engineering studio with template library and testing tools.",
			ShortDescription: "AI prompt studio with template library.",
			Price: 1990, OriginalPrice: 3980,
			PreviewImageURL: "https://images.unsplash.com/photo-1620712943543-bcc4688e7485",
			Tags:      `["ai","prompt","studio"]`,
			Features:  `["Prompt Library","A/B Testing","Version Control","Team Sharing","API Integration"]`,
			TechStack: `["React","TypeScript","Zustand","OpenAI API"]`,
			IsFeatured: 0, IsNew: 0,
		},
	}

	for _, p := range products {
		slug := generateSlug(p.Name)
		_, err := db.Exec(`INSERT OR IGNORE INTO products (category_id, name, slug, description, short_description, price, original_price, preview_image_url, tags, features, tech_stack, is_featured, is_new) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.CategoryID, p.Name, slug, p.Description, p.ShortDescription, p.Price, p.OriginalPrice, p.PreviewImageURL, p.Tags, p.Features, p.TechStack, p.IsFeatured, p.IsNew)
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	if err := initDB(); err != nil {
		fmt.Println("DB init error:", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := seedData(); err != nil {
		fmt.Println("Seed error:", err)
		os.Exit(1)
	}

	r := gin.Default()

	// ---- Health ----
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// ---- OAuth Config (user must set env vars) ----
	oauthGoogleClientID := os.Getenv("GOOGLE_CLIENT_ID")
	oauthGithubClientID := os.Getenv("GITHUB_CLIENT_ID")

	// ---- Auth ----
	r.GET("/api/auth/oauth-config", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"google_enabled": oauthGoogleClientID != "",
			"github_enabled": oauthGithubClientID != "",
			"google_client_id": oauthGoogleClientID,
		})
	})

	r.POST("/api/auth/oauth/google", func(c *gin.Context) {
		var body struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			PhotoURL    string `json:"photo_url"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Find or create user
		var user User
		err := db.QueryRow(`SELECT id, username, email, display_name, role, is_active FROM users WHERE email = ?`, body.Email).Scan(
			&user.ID, &user.Username, &user.Email, &user.DisplayName, &user.Role, &user.IsActive)
		if err != nil {
			// Create new user
			username := strings.Split(body.Email, "@")[0] + "_g"
			res, err := db.Exec(`INSERT INTO users (username, email, password_hash, display_name, created_at) VALUES (?, ?, ?, ?, ?)`,
				username, body.Email, "oauth_google", body.DisplayName, time.Now().UTC().Format(time.RFC3339))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
				return
			}
			id, _ := res.LastInsertId()
			user = User{ID: int(id), Username: username, Email: body.Email, DisplayName: body.DisplayName, Role: "customer", IsActive: 1}
		}
		token, err := generateToken(user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
	})

	r.POST("/api/auth/oauth/github", func(c *gin.Context) {
		var body struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			PhotoURL    string `json:"photo_url"`
			GithubID    string `json:"github_id"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		email := body.Email
		if email == "" {
			email = body.GithubID + "@github.local"
		}
		var user User
		err := db.QueryRow(`SELECT id, username, email, display_name, role, is_active FROM users WHERE email = ?`, email).Scan(
			&user.ID, &user.Username, &user.Email, &user.DisplayName, &user.Role, &user.IsActive)
		if err != nil {
			username := body.GithubID + "_gh"
			res, err := db.Exec(`INSERT INTO users (username, email, password_hash, display_name, created_at) VALUES (?, ?, ?, ?, ?)`,
				username, email, "oauth_github", body.DisplayName, time.Now().UTC().Format(time.RFC3339))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
				return
			}
			id, _ := res.LastInsertId()
			user = User{ID: int(id), Username: username, Email: email, DisplayName: body.DisplayName, Role: "customer", IsActive: 1}
		}
		token, err := generateToken(user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
	})

	r.POST("/api/auth/register", func(c *gin.Context) {
		var body struct {
			Username    string `json:"username"`
			Email       string `json:"email"`
			Password    string `json:"password"`
			DisplayName string `json:"display_name"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "password hashing failed"})
			return
		}
		res, err := db.Exec(`INSERT INTO users (username, email, password_hash, display_name, created_at) VALUES (?, ?, ?, ?, ?)`,
			body.Username, body.Email, string(hash), body.DisplayName, time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "username or email already exists"})
			return
		}
		id, _ := res.LastInsertId()
		user := User{ID: int(id), Username: body.Username, Email: body.Email, DisplayName: body.DisplayName, Role: "customer", IsActive: 1}
		token, err := generateToken(user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
	})

	r.POST("/api/auth/login", func(c *gin.Context) {
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var user User
		var hash string
		err := db.QueryRow(`SELECT id, username, email, password_hash, display_name, role, is_active, created_at FROM users WHERE username = ?`, body.Username).Scan(
			&user.ID, &user.Username, &user.Email, &hash, &user.DisplayName, &user.Role, &user.IsActive, &user.CreatedAt)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		token, err := generateToken(user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user, "token": token})
	})

	r.GET("/api/auth/me", authMiddleware(), func(c *gin.Context) {
		userID := c.GetInt("userID")
		var user User
		err := db.QueryRow(`SELECT id, username, email, display_name, role, is_active, created_at FROM users WHERE id = ?`, userID).Scan(
			&user.ID, &user.Username, &user.Email, &user.DisplayName, &user.Role, &user.IsActive, &user.CreatedAt)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, user)
	})

	// ---- Categories ----
	r.GET("/api/categories", func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, name, slug, icon, sort_order FROM categories ORDER BY sort_order`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		var cats []Category
		for rows.Next() {
			var cat Category
			rows.Scan(&cat.ID, &cat.Name, &cat.Slug, &cat.Icon, &cat.SortOrder)
			cats = append(cats, cat)
		}
		c.JSON(http.StatusOK, cats)
	})

	// ---- Products ----
	r.GET("/api/products", func(c *gin.Context) {
		categorySlug := c.Query("category")
		search := c.Query("search")
		featured := c.Query("featured")

		query := `SELECT p.id, p.category_id, p.name, p.slug, p.description, p.short_description, p.price, p.original_price, p.preview_image_url, p.tags, p.features, p.tech_stack, p.is_featured, p.is_new, p.rating, p.rating_count, p.download_count, c.name as category_name, c.slug as category_slug FROM products p LEFT JOIN categories c ON p.category_id = c.id WHERE 1=1`
		args := []interface{}{}

		if categorySlug != "" {
			query += ` AND c.slug = ?`
			args = append(args, categorySlug)
		}
		if featured == "1" {
			query += ` AND p.is_featured = 1`
		}
		if search != "" {
			query += ` AND (p.name LIKE ? OR p.description LIKE ? OR p.tags LIKE ?)`
			like := "%" + search + "%"
			args = append(args, like, like, like)
		}
		query += ` ORDER BY p.id`

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		var products []ProductWithCategory
		for rows.Next() {
			var p ProductWithCategory
			rows.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Slug, &p.Description, &p.ShortDescription, &p.Price, &p.OriginalPrice, &p.PreviewImageURL, &p.Tags, &p.Features, &p.TechStack, &p.IsFeatured, &p.IsNew, &p.Rating, &p.RatingCount, &p.DownloadCount, &p.CategoryName, &p.CategorySlug)
			products = append(products, p)
		}
		c.JSON(http.StatusOK, products)
	})

	r.GET("/api/products/:slug", func(c *gin.Context) {
		slug := c.Param("slug")
		var p ProductWithCategory
		err := db.QueryRow(`SELECT p.id, p.category_id, p.name, p.slug, p.description, p.short_description, p.price, p.original_price, p.preview_image_url, p.tags, p.features, p.tech_stack, p.is_featured, p.is_new, p.rating, p.rating_count, p.download_count, c.name as category_name, c.slug as category_slug FROM products p LEFT JOIN categories c ON p.category_id = c.id WHERE p.slug = ?`, slug).Scan(
			&p.ID, &p.CategoryID, &p.Name, &p.Slug, &p.Description, &p.ShortDescription, &p.Price, &p.OriginalPrice, &p.PreviewImageURL, &p.Tags, &p.Features, &p.TechStack, &p.IsFeatured, &p.IsNew, &p.Rating, &p.RatingCount, &p.DownloadCount, &p.CategoryName, &p.CategorySlug)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		c.JSON(http.StatusOK, p)
	})

	// ---- Cart ----
	cart := r.Group("/api/cart", authMiddleware())
	cart.GET("", func(c *gin.Context) {
		userID := c.GetInt("userID")
		rows, err := db.Query(`SELECT ci.id, ci.user_id, ci.product_id, ci.quantity, p.name, p.slug, p.price, p.preview_image_url FROM cart_items ci JOIN products p ON ci.product_id = p.id WHERE ci.user_id = ?`, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		var items []CartItem
		for rows.Next() {
			var item CartItem
			rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.Quantity, &item.ProductName, &item.ProductSlug, &item.ProductPrice, &item.PreviewImageURL)
			items = append(items, item)
		}
		c.JSON(http.StatusOK, items)
	})
	cart.POST("", func(c *gin.Context) {
		userID := c.GetInt("userID")
		var body struct {
			ProductID int `json:"product_id"`
			Quantity  int `json:"quantity"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if body.Quantity <= 0 {
			body.Quantity = 1
		}
		var existingID int
		err := db.QueryRow(`SELECT id FROM cart_items WHERE user_id = ? AND product_id = ?`, userID, body.ProductID).Scan(&existingID)
		if err == nil {
			_, err = db.Exec(`UPDATE cart_items SET quantity = quantity + ? WHERE id = ?`, body.Quantity, existingID)
		} else {
			_, err = db.Exec(`INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)`, userID, body.ProductID, body.Quantity)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})
	cart.DELETE("/:id", func(c *gin.Context) {
		userID := c.GetInt("userID")
		id := c.Param("id")
		_, err := db.Exec(`DELETE FROM cart_items WHERE id = ? AND user_id = ?`, id, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ---- Orders ----
	orders := r.Group("/api/orders", authMiddleware())
	orders.POST("", func(c *gin.Context) {
		userID := c.GetInt("userID")
		var body struct {
			PaymentMethod string `json:"payment_method"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			body.PaymentMethod = "promptpay"
		}
		if body.PaymentMethod == "" {
			body.PaymentMethod = "promptpay"
		}

		// Get cart items
		rows, err := db.Query(`SELECT ci.product_id, ci.quantity, p.name, p.price FROM cart_items ci JOIN products p ON ci.product_id = p.id WHERE ci.user_id = ?`, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var total float64
		var items []struct {
			ProductID int
			Quantity  int
			Name      string
			Price     float64
		}
		for rows.Next() {
			var item struct {
				ProductID int
				Quantity  int
				Name      string
				Price     float64
			}
			rows.Scan(&item.ProductID, &item.Quantity, &item.Name, &item.Price)
			total += item.Price * float64(item.Quantity)
			items = append(items, item)
		}

		if len(items) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "cart is empty"})
			return
		}

		// Get user info
		var customerName, customerEmail string
		err = db.QueryRow(`SELECT display_name, email FROM users WHERE id = ?`, userID).Scan(&customerName, &customerEmail)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
			return
		}

		orderNumber := generateOrderNumber()
		res, err := db.Exec(`INSERT INTO orders (order_number, user_id, customer_name, customer_email, total_amount, payment_method) VALUES (?, ?, ?, ?, ?, ?)`,
			orderNumber, userID, customerName, customerEmail, total, body.PaymentMethod)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		orderID, _ := res.LastInsertId()

		for _, item := range items {
			token := generateDownloadToken()
			_, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, product_price, quantity, download_token) VALUES (?, ?, ?, ?, ?, ?)`,
				orderID, item.ProductID, item.Name, item.Price, item.Quantity, token)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}

		// Clear cart
		_, _ = db.Exec(`DELETE FROM cart_items WHERE user_id = ?`, userID)

		var order Order
		db.QueryRow(`SELECT id, order_number, user_id, customer_name, customer_email, total_amount, payment_method, payment_status, order_status, created_at FROM orders WHERE id = ?`, orderID).Scan(
			&order.ID, &order.OrderNumber, &order.UserID, &order.CustomerName, &order.CustomerEmail, &order.TotalAmount, &order.PaymentMethod, &order.PaymentStatus, &order.OrderStatus, &order.CreatedAt)
		c.JSON(http.StatusOK, order)
	})

	orders.GET("", func(c *gin.Context) {
		userID := c.GetInt("userID")
		role, _ := c.Get("role")
		var query string
		var args []interface{}
		if role == "admin" {
			query = `SELECT id, order_number, user_id, customer_name, customer_email, total_amount, payment_method, payment_status, order_status, created_at FROM orders ORDER BY created_at DESC`
		} else {
			query = `SELECT id, order_number, user_id, customer_name, customer_email, total_amount, payment_method, payment_status, order_status, created_at FROM orders WHERE user_id = ? ORDER BY created_at DESC`
			args = append(args, userID)
		}
		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		var ordersList []OrderWithItems
		for rows.Next() {
			var o OrderWithItems
			rows.Scan(&o.ID, &o.OrderNumber, &o.UserID, &o.CustomerName, &o.CustomerEmail, &o.TotalAmount, &o.PaymentMethod, &o.PaymentStatus, &o.OrderStatus, &o.CreatedAt)
			ordersList = append(ordersList, o)
		}
		for i := range ordersList {
			itemRows, _ := db.Query(`SELECT id, order_id, product_id, product_name, product_price, quantity, download_token FROM order_items WHERE order_id = ?`, ordersList[i].ID)
			for itemRows.Next() {
				var item OrderItem
				itemRows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.ProductName, &item.ProductPrice, &item.Quantity, &item.DownloadToken)
				ordersList[i].Items = append(ordersList[i].Items, item)
			}
			itemRows.Close()
		}
		c.JSON(http.StatusOK, ordersList)
	})

	orders.GET("/:id", func(c *gin.Context) {
		userID := c.GetInt("userID")
		id := c.Param("id")
		var o Order
		err := db.QueryRow(`SELECT id, order_number, user_id, customer_name, customer_email, total_amount, payment_method, payment_status, order_status, created_at FROM orders WHERE id = ? AND user_id = ?`, id, userID).Scan(
			&o.ID, &o.OrderNumber, &o.UserID, &o.CustomerName, &o.CustomerEmail, &o.TotalAmount, &o.PaymentMethod, &o.PaymentStatus, &o.OrderStatus, &o.CreatedAt)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		result := OrderWithItems{Order: o}
		itemRows, _ := db.Query(`SELECT id, order_id, product_id, product_name, product_price, quantity, download_token FROM order_items WHERE order_id = ?`, o.ID)
		for itemRows.Next() {
			var item OrderItem
			itemRows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.ProductName, &item.ProductPrice, &item.Quantity, &item.DownloadToken)
			result.Items = append(result.Items, item)
		}
		itemRows.Close()
		c.JSON(http.StatusOK, result)
	})

	orders.PUT("/:id/pay", adminMiddleware(), func(c *gin.Context) {
		id := c.Param("id")
		_, err := db.Exec(`UPDATE orders SET payment_status = 'paid', order_status = 'completed' WHERE id = ?`, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	// ---- User Profile ----
	auth := r.Group("/api/auth", authMiddleware())
	auth.PUT("/me", func(c *gin.Context) {
		userID := c.GetInt("userID")
		var body struct {
			DisplayName string `json:"display_name"`
			Email       string `json:"email"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		_, err := db.Exec(`UPDATE users SET display_name = ?, email = ? WHERE id = ?`, body.DisplayName, body.Email, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		var user User
		db.QueryRow(`SELECT id, username, email, display_name, role, is_active, created_at FROM users WHERE id = ?`, userID).Scan(
			&user.ID, &user.Username, &user.Email, &user.DisplayName, &user.Role, &user.IsActive, &user.CreatedAt)
		c.JSON(http.StatusOK, user)
	})
	auth.PUT("/password", func(c *gin.Context) {
		userID := c.GetInt("userID")
		var body struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var hash string
		err := db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, userID).Scan(&hash)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.CurrentPassword)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
			return
		}
		newHash, err := bcrypt.GenerateFromPassword([]byte(body.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "password hashing failed"})
			return
		}
		_, err = db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, string(newHash), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	r.POST("/api/auth/forgot-password", func(c *gin.Context) {
		var body struct {
			Email string `json:"email"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var id int
		err := db.QueryRow(`SELECT id FROM users WHERE email = ?`, body.Email).Scan(&id)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"success": true, "message": "If the email exists, a reset link has been sent"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "If the email exists, a reset link has been sent"})
	})

	// ---- Download ----
	r.GET("/api/download/:token", func(c *gin.Context) {
		token := c.Param("token")
		var orderID int
		err := db.QueryRow(`SELECT order_id FROM order_items WHERE download_token = ?`, token).Scan(&orderID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "download not found"})
			return
		}
		var paymentStatus string
		err = db.QueryRow(`SELECT payment_status FROM orders WHERE id = ?`, orderID).Scan(&paymentStatus)
		if err != nil || paymentStatus != "paid" {
			c.JSON(http.StatusForbidden, gin.H{"error": "payment required"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Download ready", "token": token})
	})

	r.Run(":8080")
}
