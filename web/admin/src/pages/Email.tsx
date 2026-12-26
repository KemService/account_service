import { useState } from 'react'
import { ChevronRight, KeyRound, Mail, Save, Send } from 'lucide-react'
import { api, time, type SmtpSettings } from '../api'
import { Badge, Field, Form, PageHeader, Switch, useLoad } from '../components/ui'

export function EmailPage() {
  const settings = useLoad(() => api<SmtpSettings>('GET', '/smtp'), [])
  return (
    <>
      <PageHeader icon={Mail} title="Email" />
      {settings.status}
      {settings.data && (
        <>
          <ServerCard initial={settings.data} />
          <TestCard />
        </>
      )}
    </>
  )
}

function ServerCard({ initial }: { initial: SmtpSettings }) {
  const [saved, setSaved] = useState(initial)
  const [enabled, setEnabled] = useState(initial.enabled)
  const [removePassword, setRemovePassword] = useState(false)
  return (
    <details className="card">
      <summary>
        <ChevronRight size={16} className="chevron" />
        <h2>SMTP server</h2>
        {saved.enabled ? <Badge tone="ok">Enabled</Badge> : <Badge>Disabled</Badge>}
      </summary>
      <div className="card-body">
        <p className="muted">
          Used to send email verification and password reset codes. Players cannot reset a password while this is
          disabled.
        </p>
        <Form submit="Save" icon={Save} success="Saved."
          onSubmit={async (d) => {
            const password = String(d.get('password') ?? '')
            const next = await api<SmtpSettings>('PUT', '/smtp', {
              enabled,
              host: d.get('host'),
              port: Number(d.get('port')),
              security: d.get('security'),
              username: d.get('username'),
              from_address: d.get('from_address'),
              from_name: d.get('from_name'),
              // Bỏ trống là giữ mật khẩu cũ.
              password: removePassword ? '' : password || undefined,
            })
            setSaved(next)
            setRemovePassword(false)
            const input = document.getElementById('smtp-password') as HTMLInputElement | null
            if (input) input.value = ''
          }}>
          <Switch label="Send email" checked={enabled} onChange={setEnabled} />
          <Field label="Host" name="host" defaultValue={saved.host} maxLength={253} autoComplete="off" />
          <Field label="Port" name="port" type="number" min={1} max={65535} required defaultValue={saved.port} />
          <label className="field">
            <span>Security</span>
            <select name="security" defaultValue={saved.security}>
              <option value="starttls">STARTTLS (usually port 587)</option>
              <option value="tls">TLS (usually port 465)</option>
              <option value="none">None (local relay only)</option>
            </select>
          </label>
          <Field label="Username" name="username" defaultValue={saved.username} maxLength={255} autoComplete="off" />
          <Field id="smtp-password" label="Password" icon={KeyRound} name="password" type="password"
            autoComplete="new-password" disabled={removePassword} maxLength={512}
            placeholder={saved.has_password ? 'Saved. Leave empty to keep it.' : 'Not set'} />
          {saved.has_password && <Switch label="Remove the saved password" checked={removePassword} onChange={setRemovePassword} />}
          <Field label="Sender address" name="from_address" type="email" defaultValue={saved.from_address} maxLength={254} />
          <Field label="Sender name" name="from_name" defaultValue={saved.from_name} maxLength={64} />
          <p className="muted">Last updated {time(saved.updated_at)}</p>
        </Form>
      </div>
    </details>
  )
}

function TestCard() {
  return (
    <details className="card">
      <summary>
        <ChevronRight size={16} className="chevron" />
        <h2>Send a test email</h2>
      </summary>
      <div className="card-body">
        <p className="muted">Uses the saved settings, even while sending is disabled.</p>
        <Form submit="Send" icon={Send} success="Sent."
          onSubmit={(d) => api('POST', '/smtp/test', { to: d.get('to') })}>
          <Field label="Recipient" name="to" type="email" required />
        </Form>
      </div>
    </details>
  )
}
