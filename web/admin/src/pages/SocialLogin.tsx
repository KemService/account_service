import { useState } from 'react'
import { ChevronRight, KeyRound, LogIn, Save } from 'lucide-react'
import { api, apiUrls, time, type SocialProvider } from '../api'
import { Badge, Field, Form, PageHeader, Switch, useLoad } from '../components/ui'

const info = {
  google: { name: 'Google', ids: 'Client IDs', hint: 'One per line: the Android, iOS and web OAuth client IDs of your games.' },
  facebook: { name: 'Facebook', ids: 'App ID', hint: 'One Facebook app. The app secret is needed for access tokens; iOS Limited Login works without it.' },
  apple: { name: 'Apple', ids: 'Bundle IDs and Services IDs', hint: 'One ID per line. The Team ID, Key ID and private key are used to revoke Apple tokens when a player deletes their account.' },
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
  const apple = saved.provider === 'apple'
  const secretHint = saved.has_secret ? 'Saved. Leave empty to keep it.' : 'Not set'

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
              team_id: d.get('team_id') ?? '',
              key_id: d.get('key_id') ?? '',
              // Bỏ trống là giữ secret cũ.
              secret: removeSecret ? '' : secret || undefined,
            })
            setSaved(next)
            setRemoveSecret(false)
            const input = document.getElementById(`${saved.provider}-secret`) as HTMLInputElement | HTMLTextAreaElement | null
            if (input) input.value = ''
          }}>
          <Switch label={`Allow sign-in with ${name}`} checked={enabled} onChange={setEnabled} />
          <label className="field">
            <span>{ids}</span>
            <textarea name="client_ids" rows={facebook ? 1 : 3} defaultValue={saved.client_ids.join('\n')} spellCheck={false} />
          </label>
          {apple && (
            <>
              <Field label="Team ID" name="team_id" defaultValue={saved.team_id} maxLength={10} autoComplete="off" />
              <Field label="Key ID" name="key_id" defaultValue={saved.key_id} maxLength={10} autoComplete="off" />
              <label className="field">
                <span>Private key (.p8 file content)</span>
                <textarea id="apple-secret" name="secret" rows={4} disabled={removeSecret} maxLength={2048}
                  placeholder={secretHint} spellCheck={false} autoComplete="off" />
              </label>
            </>
          )}
          {facebook && (
            <>
              <Field id="facebook-secret" label="App secret" icon={KeyRound} name="secret" type="password"
                autoComplete="new-password" disabled={removeSecret} maxLength={255}
                placeholder={secretHint} />
              <DataDeletionUrl />
            </>
          )}
          {saved.has_secret && <Switch label="Remove the saved secret" checked={removeSecret} onChange={setRemoveSecret} />}
          {saved.updated_at && <p className="muted">Last updated {time(saved.updated_at)}</p>}
        </Form>
      </div>
    </details>
  )
}

// URL phải là HTTPS công khai thì Facebook mới nhận.
function DataDeletionUrl() {
  const urls = useLoad(apiUrls, [])
  return (
    <div className="field">
      <span>Data deletion request URL (enter it in the Facebook app settings)</span>
      {urls.status}
      {urls.data && <code className="url">{urls.data.public_url}/api/v1/auth/facebook/data-deletion</code>}
    </div>
  )
}
