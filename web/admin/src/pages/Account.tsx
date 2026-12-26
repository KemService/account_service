import { api, type Admin, type Session } from '../api'
import { SessionList } from '../components/SessionList'
import { Card, Field, Form, useAction, useLoad } from '../components/ui'

export function Account({ user, onChange }: { user: Admin; onChange: (u: Admin) => void }) {
  return (
    <>
      <h1>My account</h1>
      <Card title="Profile" meta={user.username} open>
        <Form submit="Save profile" success="Profile saved."
          onSubmit={async (d) => onChange(await api<Admin>('PATCH', '/auth/profile', Object.fromEntries(d)))}>
          <Field label="Name" name="display_name" defaultValue={user.display_name} required />
          <Field label="Email" name="email" type="email" defaultValue={user.email} required={!user.is_root} />
        </Form>
      </Card>
      <Card title="Change password" meta="Signs out your other devices">
        <Form reset submit="Change password" success="Password changed." onSubmit={async (d) => {
          if (d.get('new_password') !== d.get('confirm')) throw new Error('New passwords do not match')
          await api('POST', '/auth/password', {
            current_password: d.get('current_password'), new_password: d.get('new_password'),
          })
        }}>
          <Field label="Current password" name="current_password" type="password" autoComplete="current-password" required />
          <Field label="New password" name="new_password" type="password" autoComplete="new-password" required />
          <Field label="Confirm new password" name="confirm" type="password" autoComplete="new-password" required />
        </Form>
      </Card>
    </>
  )
}

export function MySessions() {
  const sessions = useLoad(() => api<Session[]>('GET', '/auth/sessions'), [])
  const action = useAction()
  const revoke = (path: string) => void action.run(() => api('DELETE', path)).then(sessions.reload)
  return (
    <>
      <h1>Sessions</h1>
      {sessions.status}
      {action.status}
      {sessions.data && (
        <div className="panel">
          <SessionList sessions={sessions.data} onRevoke={(id) => revoke('/auth/sessions/' + id)} />
          {sessions.data.length > 1 && (
            <button className="button danger" disabled={action.busy} onClick={() => revoke('/auth/sessions')}>
              Sign out all other devices
            </button>
          )}
        </div>
      )}
    </>
  )
}
