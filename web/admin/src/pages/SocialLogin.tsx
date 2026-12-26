import { useState } from 'react'
import { ChevronRight, KeyRound, LogIn, Save } from 'lucide-react'
import { api, time, type SocialProvider } from '../api'
import { Badge, Field, Form, PageHeader, Switch, useLoad } from '../components/ui'

const info = {
  google: { name: 'Google', ids: 'Client IDs', hint: 'One per line: the Android, iOS and web OAuth client IDs of your games.' },
  facebook: { name: 'Facebook', ids: 'App ID', hint: 'One Facebook app. The app secret is needed for access tokens; iOS Limited Login works without it.' },
  apple: { name: 'Apple', ids: 'Bundle IDs and Services IDs', hint: 'One per line.' },
}

export function SocialLogin() {
  const providers = useLoad(() => api<SocialProvider[]>('GET', '/social-providers'), [])
  return (
    <>
      <PageHeader icon={LogIn} title="Social login" />
      {providers.status}
      {providers.data?.map((p) => <ProviderCard key={p.provider} initial={p} />)}
    </>
  )
}

function ProviderCard({ initial }: { initial: SocialProvider }) {
  const [saved, setSaved] = useState(initial)
  const [enabled, setEnabled] = useState(initial.enabled)
  const [removeSecret, setRemoveSecret] = useState(false)
  const { name, ids, hint } = info[saved.provider]
  const facebook = saved.provider === 'facebook'

  return (
    <details className="card">
      <summary>
        <ChevronRight size={16} className="chevron" />
        <h2>{name}</h2>
        {saved.enabled ? <Badge tone="ok">Enabled</Badge> : <Badge>Disabled</Badge>}
      </summary>
      <div className="card-body">
        <p className="muted">{hint}</p>
        <Form submit="Save" icon={Save} success="Saved."
          onSubmit={async (d) => {
            const secret = String(d.get('secret') ?? '')
            const next = await api<SocialProvider>('PUT', `/social-providers/${saved.provider}`, {
              enabled,
              client_ids: String(d.get('client_ids')).split('\n').map((v) => v.trim()).filter(Boolean),
              // Bỏ trống là giữ secret cũ.
              secret: removeSecret ? '' : secret || undefined,
            })
            setSaved(next)
            setRemoveSecret(false)
            const input = document.getElementById('facebook-secret') as HTMLInputElement | null
            if (facebook && input) input.value = ''
          }}>
          <Switch label={`Allow sign-in with ${name}`} checked={enabled} onChange={setEnabled} />
          <label className="field">
            <span>{ids}</span>
            <textarea name="client_ids" rows={facebook ? 1 : 3} defaultValue={saved.client_ids.join('\n')} spellCheck={false} />
          </label>
          {facebook && (
            <>
              <Field id="facebook-secret" label="App secret" icon={KeyRound} name="secret" type="password"
                autoComplete="new-password" disabled={removeSecret} maxLength={255}
                placeholder={saved.has_secret ? 'Saved. Leave empty to keep it.' : 'Not set'} />
              {saved.has_secret && <Switch label="Remove the saved secret" checked={removeSecret} onChange={setRemoveSecret} />}
            </>
          )}
          {saved.updated_at && <p className="muted">Last updated {time(saved.updated_at)}</p>}
        </Form>
      </div>
    </details>
  )
}
