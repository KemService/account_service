import { useState } from 'react'
import { api, type Admin } from '../api'
import { Field, Form } from '../components/ui'

export function AuthPage({ onSignedIn }: { onSignedIn: (u: Admin) => void }) {
  const [register, setRegister] = useState(false)
  const submit = async (data: FormData) => {
    onSignedIn(await api<Admin>('POST', register ? '/auth/register' : '/auth/login', Object.fromEntries(data)))
  }
  return (
    <main className="auth">
      <h1>Account Admin</h1>
      <div className="panel">
        <h2>{register ? 'Create admin account' : 'Sign in'}</h2>
        <Form key={String(register)} submit={register ? 'Register' : 'Sign in'} onSubmit={submit}>
          <Field label="Username" name="username" autoComplete="username" required />
          <Field label="Password" name="password" type="password" required
            autoComplete={register ? 'new-password' : 'current-password'} />
          {register && (
            <>
              <Field label="Name" name="display_name" autoComplete="name" required />
              <Field label="Email" name="email" type="email" autoComplete="email" required />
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
