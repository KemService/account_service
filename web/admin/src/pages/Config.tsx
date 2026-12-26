import { useState } from 'react'
import { ChevronRight, Save, SlidersHorizontal } from 'lucide-react'
import { api, time, type Config } from '../api'
import { Badge, Field, Form, PageHeader, Switch, useLoad } from '../components/ui'

const save = (change: Partial<Config>) => api<Config>('PUT', '/config', change)

export function ConfigPage() {
  const config = useLoad(() => api<Config>('GET', '/config'), [])
  return (
    <>
      <PageHeader icon={SlidersHorizontal} title="Config" />
      {config.status}
      {config.data && (
        <>
          <GuestCard initial={config.data} />
          <DeletionCard initial={config.data} />
        </>
      )}
    </>
  )
}

function GuestCard({ initial }: { initial: Config }) {
  const [saved, setSaved] = useState(initial)
  const [enabled, setEnabled] = useState(initial.guest_login_enabled)
  return (
    <details className="card">
      <summary>
        <ChevronRight size={16} className="chevron" />
        <h2>Guest login</h2>
        {saved.guest_login_enabled ? <Badge tone="ok">Enabled</Badge> : <Badge>Disabled</Badge>}
      </summary>
      <div className="card-body">
        <p className="muted">
          Players can start without registering. Turning this off only stops new guest accounts; existing guests can still
          sign in. A banned guest can create another guest account.
        </p>
        <Form submit="Save" icon={Save} success="Saved."
          onSubmit={async () => setSaved(await save({ guest_login_enabled: enabled }))}>
          <Switch label="Allow new guest accounts" checked={enabled} onChange={setEnabled} />
          <p className="muted">Last updated {time(saved.updated_at)}</p>
        </Form>
      </div>
    </details>
  )
}

function DeletionCard({ initial }: { initial: Config }) {
  const [saved, setSaved] = useState(initial)
  return (
    <details className="card">
      <summary>
        <ChevronRight size={16} className="chevron" />
        <h2>Account deletion</h2>
        <Badge>{saved.account_archive_days} days</Badge>
      </summary>
      <div className="card-body">
        <p className="muted">
          How long an account stays archived before an admin can delete it permanently. A change also applies to accounts
          that are already archived.
        </p>
        <Form submit="Save" icon={Save} success="Saved."
          onSubmit={async (d) => setSaved(await save({ account_archive_days: Number(d.get('days')) }))}>
          <Field label="Archive days" name="days" type="number" min={1} max={3650} required
            defaultValue={initial.account_archive_days} />
        </Form>
      </div>
    </details>
  )
}
