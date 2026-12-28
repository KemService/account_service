import { Copy, Link, Server, Users } from 'lucide-react'
import { apiUrls } from '../api'
import { Badge, PageHeader, Table, useAction, useLoad } from '../components/ui'

type Endpoint = [method: string, path: string, auth: string, description: string]

const none = '—'
const player = 'Bearer access_token'

// Khớp với docs/api/client/ và docs/api/service/; thêm route thì thêm ở đây.
const userApi: Endpoint[] = [
  ['POST', '/api/v1/auth/register', none, 'Create a player account'],
  ['POST', '/api/v1/auth/login', none, 'Sign in and get tokens'],
  ['POST', '/api/v1/auth/social', none, 'Sign in with Google, Facebook or Apple'],
  ['POST', '/api/v1/auth/guest', none, 'Play as a guest'],
  ['GET', '/api/v1/auth/identities', player, 'List sign-in methods'],
  ['PUT', '/api/v1/auth/identities', player, 'Link a social account'],
  ['DELETE', '/api/v1/auth/identities', player, 'Unlink a social account'],
  ['POST', '/api/v1/auth/refresh', none, 'Exchange a refresh token for new tokens'],
  ['POST', '/api/v1/auth/logout', player, 'Sign out this device'],
  ['POST', '/api/v1/auth/password', player, 'Change password; a guest sets the first one'],
  ['POST', '/api/v1/auth/password/forgot', none, 'Email a password reset code'],
  ['POST', '/api/v1/auth/password/reset', none, 'Set a new password with the code'],
  ['GET', '/api/v1/auth/sessions', player, 'List signed-in devices'],
  ['POST', '/api/v1/auth/sessions/revoke', player, 'Sign out one device'],
  ['DELETE', '/api/v1/auth/sessions', player, 'Sign out all other devices'],
  ['GET', '/api/v1/me', player, 'Get profile'],
  ['PATCH', '/api/v1/me', player, 'Update profile'],
  ['GET', '/api/v1/me/avatar', player, 'Get the avatar (JPEG file)'],
  ['PUT', '/api/v1/me/avatar', player, 'Upload an avatar (JPEG or PNG)'],
  ['DELETE', '/api/v1/me/avatar', player, 'Remove the avatar'],
  ['POST', '/api/v1/me/email/verification', player, 'Email a verification code'],
  ['POST', '/api/v1/me/email/verify', player, 'Verify the email with the code'],
  ['POST', '/api/v1/me/delete', player, 'Request account deletion'],
  ['GET', '/api/v1/games', player, 'List available games'],
  ['GET', '/api/v1/me/games', player, 'List games you have played'],
  ['POST', '/api/v1/me/games/read', player, 'Check whether you have played a game'],
  ['GET', '/api/v1/me/bans', player, 'List your active bans'],
  ['POST', '/api/v1/me/ban/read', player, 'Check your ban status (game_code is optional)'],
  ['POST', '/api/v1/me/data/read', player, 'Get your game data'],
  ['PUT', '/api/v1/me/data', player, 'Replace your game data'],
  ['POST', '/api/v1/auth/facebook/data-deletion', 'signed_request', 'Facebook data deletion callback'],
  ['GET', '/data-deletion/{code}', none, 'Data deletion status page'],
  ['GET', '/healthz', none, 'Health check'],
]

const serviceApi: Endpoint[] = [
  ['POST', '/internal/users/authenticate', 'Bearer SECRET_KEY', 'Verify a player token (game_code and read_user_data are optional)'],
  ['POST', '/internal/users/authenticate/batch', 'Bearer SECRET_KEY', 'Verify up to 20 player tokens (game_code and read_user_data are optional)'],
  ['POST', '/internal/users/status', 'Bearer SECRET_KEY', 'Check an authenticated player (read_user_data is optional)'],
  ['POST', '/internal/users/status/batch', 'Bearer SECRET_KEY', 'Check up to 20 authenticated players (read_user_data is optional)'],
  ['POST', '/internal/users/data/read', 'Bearer SECRET_KEY', 'Get game data of a player'],
  ['PUT', '/internal/users/data', 'Bearer SECRET_KEY', 'Replace game data of a player'],
  ['POST', '/internal/users/data/batch/read', 'Bearer SECRET_KEY', 'Get game data of up to 20 players'],
  ['PUT', '/internal/users/data/batch', 'Bearer SECRET_KEY', 'Replace game data of up to 20 players'],
  ['GET', '/healthz', none, 'Health check'],
]

export function ApiUrls() {
  const urls = useLoad(apiUrls, [])
  const copy = useAction()

  const section = (title: string, Icon: typeof Users, base: string, endpoints: Endpoint[]) => (
    <section className="api-section">
      <h2><Icon size={18} />{title}</h2>
      <Table head={['Method', 'URL', 'Authorization', 'Description', '']}>
        {endpoints.map(([method, path, auth, description]) => (
          <tr key={method + path}>
            <td><Badge>{method}</Badge></td>
            <td><code className="url">{base + path}</code></td>
            <td>{auth === none ? none : <code>{auth}</code>}</td>
            <td>{description}</td>
            <td>
              <button type="button" className="icon-button" aria-label={`Copy ${method} ${path} URL`} title="Copy URL"
                disabled={copy.busy}
                onClick={() => void copy.run(() => navigator.clipboard.writeText(base + path), `Copied ${base + path}`)}>
                <Copy size={16} />
              </button>
            </td>
          </tr>
        ))}
      </Table>
    </section>
  )

  return (
    <>
      <PageHeader icon={Link} title="API URLs" />
      {urls.status}
      <div className="copy-status">{copy.status}</div>
      {urls.data && (
        <>
          {section('User API', Users, urls.data.public_url, userApi)}
          {section('Service API', Server, urls.data.internal_url, serviceApi)}
        </>
      )}
    </>
  )
}
