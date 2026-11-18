/**
 * 密钥协商（ECDH）工具的演示夹具。
 *
 * ⚠️ 这里的密钥是**一次性生成的测试密钥**，仅用于演示页面交互，
 * **不是任何真实系统的密钥**，也不对应任何线上身份。
 *
 * 两把**互相独立**的 P-256 密钥：一把做本地私钥，另一把做对端公钥，
 * 这样演示的是**真实的**密钥协商流程（双方持有不同密钥）。
 */

/** 本地私钥（P-256，SEC1 格式）。 */
export const TEST_ECDH_LOCAL_PRIVATE_KEY = `-----BEGIN EC PRIVATE KEY-----
MHcCAQEEIEll0ZwEgxw2fVH2JSvy9Z5xKfV6mD7P78vb5rNmpkkQoAoGCCqGSM49
AwEHoUQDQgAEN446j5S36yPirAIxUkJlPtlgwhb0GoV386MaWSRK2KQEKQ17/M10
4auxhuHo8VtqhY83aNyx26NwOOviQTzFpw==
-----END EC PRIVATE KEY-----`

/** 对端公钥（P-256，SPKI 格式）。 */
export const TEST_ECDH_PEER_PUBLIC_KEY = `-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAErqomfdI7q7Zu1wvWu9LEfG6e4j/W
HbV+VvIObHG6TAS9cjMXr82SXCAFokv3PggwL6jRozzxOX7RpyJ13bfQjA==
-----END PUBLIC KEY-----`
