package cache

import (
	"reflect"
	"testing"

	"github.com/yourname/my-gin-app/internal/infrastructure/config"
)

// TestNewValkeyClient_ValidConfig は有効な設定でのValkeyクライアント作成をテストする
func TestNewValkeyClient_ValidConfig(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		ValkeyHost:     "localhost",
		ValkeyPort:     "6379",
		ValkeyPassword: "",
	}

	// Act
	client := NewValkeyClient(cfg)

	// Assert
	if client == nil {
		t.Fatal("NewValkeyClient returned nil")
	}

	// クライアントの型確認（interfaceとして扱う）
	if client == nil {
		t.Error("NewValkeyClient should return a valid client")
	}

	// クライアントのオプションを検証
	options := client.Options()
	if options == nil {
		t.Fatal("Client options should not be nil")
	}

	expectedAddr := "localhost:6379"
	if options.Addr != expectedAddr {
		t.Errorf("Expected address %s, got %s", expectedAddr, options.Addr)
	}

	if options.Password != "" {
		t.Errorf("Expected empty password, got %s", options.Password)
	}

	if options.DB != 0 {
		t.Errorf("Expected DB 0, got %d", options.DB)
	}
}

// TestNewValkeyClient_WithPassword はパスワード付き設定でのValkeyクライアント作成をテストする
func TestNewValkeyClient_WithPassword(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		ValkeyHost:     "redis.example.com",
		ValkeyPort:     "6380",
		ValkeyPassword: "secret123",
	}

	// Act
	client := NewValkeyClient(cfg)

	// Assert  
	if client == nil {
		t.Fatal("NewValkeyClient returned nil")
	}

	options := client.Options()
	if options == nil {
		t.Fatal("Client options should not be nil")
	}

	expectedAddr := "redis.example.com:6380"
	if options.Addr != expectedAddr {
		t.Errorf("Expected address %s, got %s", expectedAddr, options.Addr)
	}

	if options.Password != "secret123" {
		t.Errorf("Expected password 'secret123', got %s", options.Password)
	}

	if options.DB != 0 {
		t.Errorf("Expected DB 0, got %d", options.DB)
	}
}

// TestNewValkeyClient_DifferentConfigurations は様々な設定パターンをテストする
func TestNewValkeyClient_DifferentConfigurations(t *testing.T) {
	tests := []struct {
		name           string
		config         *config.Config
		expectedAddr   string
		expectedPasswd string
		expectedDB     int
	}{
		{
			name: "デフォルト設定",
			config: &config.Config{
				ValkeyHost:     "localhost",
				ValkeyPort:     "6379",
				ValkeyPassword: "",
			},
			expectedAddr:   "localhost:6379",
			expectedPasswd: "",
			expectedDB:     0,
		},
		{
			name: "カスタムホスト・ポート",
			config: &config.Config{
				ValkeyHost:     "valkey.internal",
				ValkeyPort:     "6380",
				ValkeyPassword: "",
			},
			expectedAddr:   "valkey.internal:6380",
			expectedPasswd: "",
			expectedDB:     0,
		},
		{
			name: "パスワード付き",
			config: &config.Config{
				ValkeyHost:     "secure.valkey.com",
				ValkeyPort:     "6379",
				ValkeyPassword: "very_secure_password",
			},
			expectedAddr:   "secure.valkey.com:6379",
			expectedPasswd: "very_secure_password",
			expectedDB:     0,
		},
		{
			name: "IPv6アドレス",
			config: &config.Config{
				ValkeyHost:     "::1",
				ValkeyPort:     "6379",
				ValkeyPassword: "",
			},
			expectedAddr:   "::1:6379",
			expectedPasswd: "",
			expectedDB:     0,
		},
		{
			name: "特殊文字を含むパスワード",
			config: &config.Config{
				ValkeyHost:     "localhost",
				ValkeyPort:     "6379",
				ValkeyPassword: "p@ssw0rd!#$%",
			},
			expectedAddr:   "localhost:6379",
			expectedPasswd: "p@ssw0rd!#$%",
			expectedDB:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			client := NewValkeyClient(tt.config)

			// Assert
			if client == nil {
				t.Fatal("NewValkeyClient returned nil")
			}

			options := client.Options()
			if options == nil {
				t.Fatal("Client options should not be nil")
			}

			if options.Addr != tt.expectedAddr {
				t.Errorf("Address: expected %s, got %s", tt.expectedAddr, options.Addr)
			}

			if options.Password != tt.expectedPasswd {
				t.Errorf("Password: expected %s, got %s", tt.expectedPasswd, options.Password)
			}

			if options.DB != tt.expectedDB {
				t.Errorf("DB: expected %d, got %d", tt.expectedDB, options.DB)
			}
		})
	}
}

// TestNewValkeyClient_NilConfig はnil設定での動作をテストする
func TestNewValkeyClient_NilConfig(t *testing.T) {
	// Act & Assert - パニックが発生する可能性を確認
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil config: %v", r)
		}
	}()

	client := NewValkeyClient(nil)

	// もしパニックが発生しなかった場合
	if client == nil {
		t.Error("NewValkeyClient should handle nil config gracefully or panic")
	}
}

// TestNewValkeyClient_EmptyConfig は空の設定での動作をテストする
func TestNewValkeyClient_EmptyConfig(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		ValkeyHost:     "",
		ValkeyPort:     "",
		ValkeyPassword: "",
	}

	// Act
	client := NewValkeyClient(cfg)

	// Assert
	if client == nil {
		t.Fatal("NewValkeyClient returned nil")
	}

	options := client.Options()
	if options == nil {
		t.Fatal("Client options should not be nil")
	}

	// 空の設定でのアドレス構築結果を確認
	expectedAddr := ":"
	if options.Addr != expectedAddr {
		t.Errorf("Expected address %s, got %s", expectedAddr, options.Addr)
	}
}

// TestNewValkeyClient_ClientType はクライアントの型と基本機能をテストする
func TestNewValkeyClient_ClientType(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		ValkeyHost:     "localhost",
		ValkeyPort:     "6379",
		ValkeyPassword: "",
	}

	// Act
	client := NewValkeyClient(cfg)

	// Assert
	if client == nil {
		t.Fatal("NewValkeyClient returned nil")
	}

	// クライアントが基本的なRedisメソッドを持っていることを確認
	clientType := reflect.TypeOf(client)
	
	// Pingメソッドの存在確認
	pingMethod, hasPing := clientType.MethodByName("Ping")
	if !hasPing {
		t.Error("Client should have Ping method")
	} else {
		// Pingメソッドのシグネチャ確認
		if pingMethod.Type.NumIn() != 2 { // receiver + context
			t.Error("Ping method should accept context parameter")
		}
	}

	// Setメソッドの存在確認
	_, hasSet := clientType.MethodByName("Set")
	if !hasSet {
		t.Error("Client should have Set method")
	}

	// Getメソッドの存在確認
	_, hasGet := clientType.MethodByName("Get")
	if !hasGet {
		t.Error("Client should have Get method")
	}

	// Closeメソッドの存在確認
	_, hasClose := clientType.MethodByName("Close")
	if !hasClose {
		t.Error("Client should have Close method")
	}
}

// TestNewValkeyClient_AddressFormatting はアドレスのフォーマットをテストする
func TestNewValkeyClient_AddressFormatting(t *testing.T) {
	tests := []struct {
		name         string
		host         string
		port         string
		expectedAddr string
	}{
		{
			name:         "標準的なホスト・ポート",
			host:         "localhost",
			port:         "6379",
			expectedAddr: "localhost:6379",
		},
		{
			name:         "IPアドレス",
			host:         "192.168.1.100",
			port:         "6380",
			expectedAddr: "192.168.1.100:6380",
		},
		{
			name:         "ドメイン名",
			host:         "redis.example.com",
			port:         "6379",
			expectedAddr: "redis.example.com:6379",
		},
		{
			name:         "IPv6アドレス",
			host:         "2001:db8::1",
			port:         "6379",
			expectedAddr: "2001:db8::1:6379",
		},
		{
			name:         "ポート番号ゼロ",
			host:         "localhost",
			port:         "0",
			expectedAddr: "localhost:0",
		},
		{
			name:         "高ポート番号",
			host:         "localhost",
			port:         "65535",
			expectedAddr: "localhost:65535",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			cfg := &config.Config{
				ValkeyHost: tt.host,
				ValkeyPort: tt.port,
			}

			// Act
			client := NewValkeyClient(cfg)

			// Assert
			if client == nil {
				t.Fatal("NewValkeyClient returned nil")
			}

			options := client.Options()
			if options.Addr != tt.expectedAddr {
				t.Errorf("Expected address %s, got %s", tt.expectedAddr, options.Addr)
			}
		})
	}
}

// TestNewValkeyClient_DefaultDatabase はデフォルトデータベースの設定をテストする
func TestNewValkeyClient_DefaultDatabase(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		ValkeyHost:     "localhost",
		ValkeyPort:     "6379",
		ValkeyPassword: "",
	}

	// Act
	client := NewValkeyClient(cfg)

	// Assert
	if client == nil {
		t.Fatal("NewValkeyClient returned nil")
	}

	options := client.Options()
	if options.DB != 0 {
		t.Errorf("Expected default database 0, got %d", options.DB)
	}

	// DBが正しく設定されていることを確認
	if options.DB < 0 || options.DB > 15 {
		t.Errorf("Database number should be between 0-15, got %d", options.DB)
	}
}

// TestNewValkeyClient_OptionsConsistency は設定オプションの一貫性をテストする
func TestNewValkeyClient_OptionsConsistency(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		ValkeyHost:     "test.redis.com",
		ValkeyPort:     "6380",
		ValkeyPassword: "test_password",
	}

	// Act
	client := NewValkeyClient(cfg)

	// Assert
	if client == nil {
		t.Fatal("NewValkeyClient returned nil")
	}

	options := client.Options()
	
	// 複数回Optionsを呼び出しても同じ結果が返されることを確認
	options2 := client.Options()
	
	if options.Addr != options2.Addr {
		t.Error("Options should be consistent across multiple calls")
	}
	
	if options.Password != options2.Password {
		t.Error("Password should be consistent across multiple calls")
	}
	
	if options.DB != options2.DB {
		t.Error("Database should be consistent across multiple calls")
	}

	// 設定された値が正しく反映されていることを再確認
	if options.Addr != "test.redis.com:6380" {
		t.Errorf("Address not properly set: got %s", options.Addr)
	}
	
	if options.Password != "test_password" {
		t.Errorf("Password not properly set: got %s", options.Password)
	}
}