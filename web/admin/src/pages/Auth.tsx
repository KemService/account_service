import { useState } from 'react'
import { IdCard, Lock, LogIn, Mail, ShieldCheck, UserPlus, UserRound } from 'lucide-react'
import { api, type Admin } from '../api'
import { Field, Form } from '../components/ui'

export function AuthPage({ onSignedIn }: { onSignedIn: (u: Admin) => void }) {
  const [register, setRegister] = useState(false)
  const submit = async (data: FormData) => {
    if (register && data.get('password') !== data.get('confirm')) throw new Error('Passwords do not match')
    data.delete('confirm')
    onSignedIn(await api<Admin>('POST', register ? '/auth/register' : '/auth/login', Object.fromEntries(data)))
  }
  return (
    <main className="auth">
      <div className="panel">
        <div className="center">
          <span className="logo"><ShieldCheck size={24} /></span>
          <h1>Account Admin</h1>
          <p className="muted">{register ? 'Create admin account' : 'Sign in'}</p>
        </div>
        <Form key={String(register)} submit={register ? 'Register' : 'Sign in'} icon={register ? UserPlus : LogIn} onSubmit={submit}>
          <Field label="Username" icon={UserRound} name="username" autoComplete="username" required />
          <Field label="Password" icon={Lock} name="password" type="password" required
            autoComplete={register ? 'new-password' : 'current-password'} />
          {register && (
            <>
              <Field label="Confirm password" icon={Lock} name="confirm" type="password" autoComplete="new-password" required />
              <Field label="Name" icon={IdCard} name="display_name" autoComplete="name" required />
              <Field label="Email" icon={Mail} name="email" type="email" autoComplete="email" required />
              <p className="muted">New accounts must be approved by the root admin.</p>
            </>
          )}
        </Form>
        <button className="link" onClick={() => setRegister(!register)}>
          {register ? 'I already have an account' : 'Register a new admin account'}
        </button>
      </div>
    </main>
  )
}
