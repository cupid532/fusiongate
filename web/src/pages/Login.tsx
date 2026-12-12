import { useState } from "react"
import { ArrowRight, Eye, EyeOff } from "lucide-react"
import gate from "@/gate.svg"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { GatewayArt } from "@/components/GatewayArt"
import { useAuth } from "@/providers/auth"

export function Login() {
  const { login } = useAuth()
  const [password, setPassword] = useState("")
  const [error, setError] = useState("")
  const [visible, setVisible] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!password || submitting) return
    setSubmitting(true)
    setError("")
    try {
      await login(password)
    } catch (err) {
      setError(err instanceof Error ? err.message : "登录失败")
      setSubmitting(false)
    }
  }

  const version = document.querySelector('meta[name="fusiongate-version"]')?.getAttribute("content")
  return (
    <main className="login-page">
      <div className="login-print">
        <div className="wordmark"><img src={gate} alt="" width="34" height="34" /> FusionGate</div>
        <GatewayArt />
        <div className="login-stamp">
          <span>模型网关</span>
          <span>{version?.startsWith("{{") ? "开发版" : version}</span>
        </div>
      </div>
      <div className="login-access">
        <form id="fusiongate-admin-login" autoComplete="on" onSubmit={handleSubmit} className="login-form">
          <h1>登录控制台</h1>
          <p className="mt-2 mb-9 font-mono text-sm text-muted-foreground">{location.host}</p>
          <Label htmlFor="password">管理员密码</Label>
          <div className="relative mt-2">
            <Input id="password" name="password" type={visible ? "text" : "password"} autoComplete="current-password" placeholder="输入管理员密码"
              value={password} onChange={(e) => setPassword(e.target.value)} className="h-11 pr-12" autoFocus required aria-describedby={error ? "login-error" : undefined} aria-invalid={!!error} />
            <button type="button" className="absolute inset-y-0 right-0 grid w-11 place-items-center text-muted-foreground hover:text-foreground"
              aria-label={visible ? "隐藏密码" : "显示密码"} onClick={() => setVisible(!visible)}>
              {visible ? <EyeOff size={17} /> : <Eye size={17} />}
            </button>
          </div>
          {error && <div id="login-error" role="alert" className="mt-2 text-sm text-destructive">{error}</div>}
          <Button type="submit" disabled={submitting || !password} className="mt-6 h-11 w-full justify-between">
            {submitting ? "登录中…" : "进入控制台"}<ArrowRight />
          </Button>
        </form>
      </div>
    </main>
  )
}
