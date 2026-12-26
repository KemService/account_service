import { KeyRound, Lock, LogOut, Mail, MonitorSmartphone, Save, UserRound } from 'lucide-react'
import { api, type Admin, type Session } from '../api'
import { SessionList } from '../components/SessionList'
import { Field, Form, PageHeader, useAction, useLoad } from '../components/ui'

export function Profile({ user, onChange }: { user: Admin; onChange: (u: Admin) => void }) {
  return (
    <>
      <PageHeader icon={UserRound} title="Profile" />
      <div className="panel narrow">
        <p className="muted">Signed in as <strong>{user.username}</strong></p>
        <Form submit="Save profile" icon={Save} success="Profile saved."
          onSubmit={async (d) => onChange(await api<Admin>('PATCH', '/auth/profile', Object.fromEntries(d)))}>
          <Field label="Name" icon={UserRound} name="display_name" defaultValue={user.display_name} required />
          <Field label="Email" icon={Mail} name="email" type="email" defaultValue={user.email} required={!user.is_root} />
        </Form>
      </div>
    </>
  )
}

export function Password() {
  return (
    <>
      <PageHeader icon={KeyRound} title="Change password" />
      <div className="panel narrow">
        <p className="muted">Changing your password signs out your other devices.</p>
        <Form reset submit="Change password" icon={KeyRound} success="Password changed." onSubmit={async (d) => {
          if (d.get('new_password') !== d.get('confirm')) throw new Error('New passwords do not match')
          await api('POST', '/auth/password', {
            current_password: d.get('current_password'), new_password: d.get('new_password'),
          })
        }}>
          <Field label="Current password" icon={Lock} name="current_password" type="password" autoComplete="current-password" required />
          <Field label="New password" icon={KeyRound} name="new_password" type="password" autoComplete="new-password" required />
          <Field label="Confirm new password" icon={KeyRound} name="confirm" type="password" autoComplete="new-password" required />
        </Form>
      </div>
    </>
  )
}

export function MySessions() {
  const sessions = useLoad(() => api<Session[]>('GET', '/auth/sessions'), [])
  const action = useAction()
  const revoke = (path: string) => void action.run(() => api('DELETE', path)).then(sessions.reload)
  return (
    <>
      <PageHeader icon={MonitorSmartphone} title="Sessions">
        {sessions.data && sessions.data.length > 1 && (
          <button className="button danger" disabled={action.busy} onClick={() => revoke('/auth/sessions')}>
            <LogOut size={16} />Sign out all other devices
          </button>
        )}
      </PageHeader>
      {sessions.status}
      {action.status}
      {sessions.data && (
        <div className="panel">
          <SessionList sessions={sessions.data} onRevoke={(id) => revoke('/auth/sessions/' + id)} />
        </div>
      )}
    </>
  )
}
