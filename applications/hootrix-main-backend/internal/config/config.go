package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

/*
   Author : lucbine
   DateTime : 2024/4/1
   Description :
*/

type config struct {
	// 数据库配置
	Viper map[string]*viper.Viper
	Env   string
	sync.RWMutex
	// 配置变化回调函数
	onConfigChange func(string)
	// 文件监控器
	watcher *fsnotify.Watcher
	// 配置文件路径
	configPath string
}

var (
	c         *config
	parseOnce sync.Once
	parseDone bool
	watchOnce sync.Once
	watchDone bool
)

// NormalizeConfigEnv maps legacy -env names and aliases to dev | prod | test.
func NormalizeConfigEnv(env string) string {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "local":
		return "dev"
	case "cloud":
		return "prod"
	case "cloud-test":
		return "test"
	default:
		return strings.TrimSpace(env)
	}
}

func Parse(env string) {
	env = NormalizeConfigEnv(env)
	parseOnce.Do(func() {
		c = &config{
			Env: env,
		}
		//配置文件目录
		configPath := fmt.Sprintf("conf/%s", env)
		c.configPath = configPath

		fmt.Println("configPath:", configPath)

		dirInfos, err := os.ReadDir(configPath)
		if err != nil {
			panic(err)
		}

		c.Viper = make(map[string]*viper.Viper, len(dirInfos))

		for _, value := range dirInfos {
			if value.IsDir() {
				continue
			}
			v := viper.New()
			v.SetConfigFile(filepath.Join(configPath, value.Name()))
			v.SetConfigType("toml")
			if err := v.ReadInConfig(); err != nil {
				panic(err)
			}
			log.Println("using config file", v.ConfigFileUsed())
			filename := strings.SplitN(value.Name(), ".", 2)[0]
			c.Viper[filename] = v
		}
		parseDone = true
		log.Println("配置解析完成")
	})
}

// 当前运行环境
func GetEnv() string {
	c.RLock()
	defer c.RUnlock()
	return c.Env
}

func splitKey(key string) []string {
	return strings.SplitN(key, ".", 2)
}

func GetInt(key string) int {
	keys := splitKey(key)
	c.RLock()
	defer c.RUnlock()
	return c.Viper[keys[0]].GetInt(keys[1])
}

func GetBool(key string) bool {
	keys := splitKey(key)
	c.RLock()
	defer c.RUnlock()
	return c.Viper[keys[0]].GetBool(keys[1])
}

func GetString(key string) (res string) {
	if c == nil {
		return ""
	}
	keys := splitKey(key)
	c.RLock()
	defer c.RUnlock()
	v, ok := c.Viper[keys[0]]
	if !ok || v == nil {
		return ""
	}
	return v.GetString(keys[1])
}

// IsReady reports whether Parse has finished and config is safe to read.
func IsReady() bool {
	if c == nil {
		return false
	}
	c.RLock()
	defer c.RUnlock()
	return parseDone
}

// ApplyListenPortOverride overrides app.HTTPServer.Listen when flagPort or envVar is set.
// flagPort takes precedence; envVar is read when flagPort <= 0.
func ApplyListenPortOverride(flagPort int, envVar string) {
	port := flagPort
	if port <= 0 && envVar != "" {
		if v := strings.TrimSpace(os.Getenv(envVar)); v != "" {
			if p, err := strconv.Atoi(v); err == nil {
				port = p
			}
		}
	}
	if port <= 0 || port > 65535 {
		return
	}
	keys := splitKey("app.HTTPServer.Listen")
	c.Lock()
	defer c.Unlock()
	c.Viper[keys[0]].Set(keys[1], fmt.Sprintf(":%d", port))
}

func GetDuration(key string) time.Duration {
	keys := splitKey(key)
	c.RLock()
	defer c.RUnlock()
	return c.Viper[keys[0]].GetDuration(keys[1])
}

func UnmarshalKey(key string, rawVal interface{}) error {
	keys := splitKey(key)
	c.RLock()
	defer c.RUnlock()
	return c.Viper[keys[0]].UnmarshalKey(keys[1], rawVal)
}

func Unmarshal(key string, rawVal interface{}) error {
	c.RLock()
	defer c.RUnlock()
	return c.Viper[key].Unmarshal(rawVal)
}

// 应用项目名称

func AppName() string {
	return c.Viper["app"].GetString("AppNames")
}

func SigningKey() []byte {
	signingKey := c.Viper["app"].GetString("SigningKey")
	return []byte(signingKey)
}

func JwtATokenExpire() int {
	return c.Viper["app"].GetInt("JwtATokenExpire")
}

func JwtRTokenExpire() int {
	return c.Viper["app"].GetInt("JwtRTokenExpire")
}

// 设置配置变化回调函数
func SetConfigChangeCallback(callback func(string)) {
	c.Lock()
	defer c.Unlock()
	c.onConfigChange = callback
}

// 启动配置监控
func StartWatch() error {
	var err error
	watchOnce.Do(func() {
		c.watcher, err = fsnotify.NewWatcher()
		if err != nil {
			err = fmt.Errorf("创建文件监控器失败: %v", err)
			return
		}

		// 监控配置文件目录
		err = c.watcher.Add(c.configPath)
		if err != nil {
			err = fmt.Errorf("添加监控目录失败: %v", err)
			return
		}

		// 启动监控协程
		go c.watchConfig()

		log.Println("配置监控已启动，监控目录:", c.configPath)
		watchDone = true
	})
	return err
}

// 停止配置监控
func StopWatch() error {
	if c.watcher != nil {
		return c.watcher.Close()
	}
	return nil
}

// 监控配置文件变化
func (c *config) watchConfig() {
	for {
		select {
		case event, ok := <-c.watcher.Events:
			if !ok {
				return
			}
			// 只处理写入和重命名事件
			if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Rename == fsnotify.Rename {
				c.handleConfigChange(event.Name)
			}
		case err, ok := <-c.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("配置监控错误: %v", err)
		}
	}
}

// 处理配置变化
func (c *config) handleConfigChange(filename string) {
	// 获取文件名（不含扩展名）
	baseName := filepath.Base(filename)
	configName := strings.SplitN(baseName, ".", 2)[0]

	// 检查是否是已知的配置文件
	c.RLock()
	viperInstance, exists := c.Viper[configName]
	c.RUnlock()

	if !exists {
		return
	}

	// 重新读取配置文件
	err := viperInstance.ReadInConfig()
	if err != nil {
		log.Printf("重新读取配置文件失败 %s: %v", filename, err)
		return
	}

	log.Printf("配置文件已更新: %s", filename)

	// 调用回调函数
	if c.onConfigChange != nil {
		c.onConfigChange(configName)
	}
}

// 手动重载指定配置
func ReloadConfig(configName string) error {
	c.RLock()
	viperInstance, exists := c.Viper[configName]
	c.RUnlock()

	if !exists {
		return fmt.Errorf("配置 %s 不存在", configName)
	}

	err := viperInstance.ReadInConfig()
	if err != nil {
		return fmt.Errorf("重载配置 %s 失败: %v", configName, err)
	}

	log.Printf("配置 %s 已手动重载", configName)

	// 调用回调函数
	if c.onConfigChange != nil {
		c.onConfigChange(configName)
	}

	return nil
}

// 重载所有配置
func ReloadAllConfigs() error {
	c.RLock()
	defer c.RUnlock()

	var errors []string
	for configName, viperInstance := range c.Viper {
		err := viperInstance.ReadInConfig()
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", configName, err))
		} else {
			log.Printf("配置 %s 已重载", configName)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("部分配置重载失败: %v", errors)
	}

	// 调用回调函数
	if c.onConfigChange != nil {
		c.onConfigChange("all")
	}

	return nil
}
