package cache

type Mode string

const (
	// Cluster redis集群模式
	Cluster Mode = "cluster"
	// Single redis 单机模式
	Single Mode = "single"
	// Local 本地缓存
	Local Mode = "local"
	// Auto 自动检测 根据addrs判断
	Auto Mode = "auto"
)

type Config struct {
	Addrs    string `mapstructure:"addrs"`    //redis缓存服务器地址
	Username string `mapstructure:"username"` //redis缓存服务器用户名
	Password string `mapstructure:"password"` //redis缓存服务器密码
	Db       int    `mapstructure:"db"`       //redis单实例时db
	Mode     Mode   `mapstructure:"mode"`     //模式cluster,single,local,auto
	Shard    int    `mapstructure:"shard"`    //分片，2的指数
}
