import { GoauthProvider, useSession, useSignIn, useSignUp, useSignOut, useListSessions, useDeleteSession, useDeleteAllOtherSessions } from 'goauth-client/react';
import { GoauthClient } from 'goauth-client';
import { useState } from 'react';

const client = new GoauthClient({
  baseURL: 'http://localhost:3000/auth',
});

function SessionsPanel() {
  const { data: sessionsData, isLoading: sessionsLoading, refetch: refetchSessions } = useListSessions();
  const deleteSession = useDeleteSession();
  const deleteAllOthers = useDeleteAllOtherSessions();

  if (sessionsLoading) {
    return <div style={{ padding: '1rem', color: '#666' }}>Loading sessions...</div>;
  }

  if (!sessionsData) {
    return <div style={{ padding: '1rem', color: '#666' }}>Could not load sessions</div>;
  }

  return (
    <div style={{ marginTop: '1rem', padding: '1rem', backgroundColor: '#f5f5f5', borderRadius: '8px' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
        <h3>Sessions ({sessionsData.count})</h3>
        {sessionsData.count > 1 && (
          <button
            onClick={() => deleteAllOthers.mutate()}
            disabled={deleteAllOthers.isPending}
            style={{ backgroundColor: '#ff6b6b', color: 'white', border: 'none', padding: '0.5rem 1rem', borderRadius: '4px', cursor: 'pointer' }}
          >
            {deleteAllOthers.isPending ? 'Signing out...' : 'Sign out all other sessions'}
          </button>
        )}
      </div>

      {sessionsData.sessions.map((session) => (
        <div
          key={session.id}
          style={{
            padding: '1rem',
            marginBottom: '0.5rem',
            backgroundColor: session.isCurrent ? '#e8f5e9' : 'white',
            borderRadius: '4px',
            border: session.isCurrent ? '2px solid #4caf50' : '1px solid #ddd',
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'start' }}>
            <div>
              <div style={{ fontWeight: 'bold', marginBottom: '0.25rem' }}>
                {session.isCurrent && <span style={{ color: '#4caf50', marginRight: '0.5rem' }}>Current</span>}
                {session.userAgent.split(' ')[0] || 'Unknown Browser'}
              </div>
              <div style={{ fontSize: '0.875rem', color: '#666' }}>
                <div>IP: {session.ipAddress || 'Unknown'}</div>
                <div>Created: {new Date(session.createdAt).toLocaleString()}</div>
                <div>Expires: {new Date(session.expiresAt).toLocaleString()}</div>
              </div>
            </div>
            {!session.isCurrent && (
              <button
                onClick={() => deleteSession.mutate(session.id)}
                disabled={deleteSession.isPending}
                style={{ backgroundColor: '#ff6b6b', color: 'white', border: 'none', padding: '0.5rem 1rem', borderRadius: '4px', cursor: 'pointer' }}
              >
                {deleteSession.isPending ? 'Deleting...' : 'Delete'}
              </button>
            )}
          </div>
        </div>
      ))}
    </div>
  );
}

function AuthDemo() {
  const { data: session, isLoading, error } = useSession();
  const signIn = useSignIn();
  const signUp = useSignUp();
  const signOut = useSignOut();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [isSignUp, setIsSignUp] = useState(false);
  const [showSessions, setShowSessions] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      if (isSignUp) {
        await signUp.mutateAsync({ email, password });
      } else {
        await signIn.mutateAsync({ email, password });
      }
    } catch (err) {
      console.error('Auth error:', err);
    }
  };

  if (isLoading) {
    return <div>Loading...</div>;
  }

  if (error) {
    console.error('Session error:', error);
  }

  return (
    <div style={{ padding: '2rem', fontFamily: 'system-ui', maxWidth: '600px', margin: '0 auto' }}>
      <h1>GoAuth Demo</h1>

      {session ? (
        <div>
          <div style={{ padding: '1rem', backgroundColor: '#e3f2fd', borderRadius: '8px', marginBottom: '1rem' }}>
            <h2>Signed in as: {session.user.email}</h2>
            <p style={{ margin: '0.5rem 0' }}>User ID: {session.user.id}</p>
            <p style={{ margin: '0.5rem 0' }}>Email Verified: {session.user.emailVerified ? 'Yes' : 'No'}</p>
          </div>

          <div style={{ display: 'flex', gap: '1rem', marginBottom: '1rem' }}>
            <button
              onClick={() => setShowSessions(!showSessions)}
              style={{ backgroundColor: '#2196f3', color: 'white', border: 'none', padding: '0.75rem 1.5rem', borderRadius: '4px', cursor: 'pointer', flex: 1 }}
            >
              {showSessions ? 'Hide Sessions' : 'View Sessions'}
            </button>
            <button
              onClick={() => signOut.mutate()}
              disabled={signOut.isPending}
              style={{ backgroundColor: '#ff6b6b', color: 'white', border: 'none', padding: '0.75rem 1.5rem', borderRadius: '4px', cursor: 'pointer', flex: 1 }}
            >
              {signOut.isPending ? 'Signing out...' : 'Sign Out'}
            </button>
          </div>

          {showSessions && <SessionsPanel />}
        </div>
      ) : (
        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '1rem', maxWidth: '300px' }}>
          <h2>{isSignUp ? 'Sign Up' : 'Sign In'}</h2>
          <input
            type="email"
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            style={{ padding: '0.75rem', borderRadius: '4px', border: '1px solid #ddd' }}
          />
          <input
            type="password"
            placeholder="Password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            style={{ padding: '0.75rem', borderRadius: '4px', border: '1px solid #ddd' }}
          />
          <button type="submit" disabled={signIn.isPending || signUp.isPending} style={{ padding: '0.75rem', borderRadius: '4px', backgroundColor: '#4caf50', color: 'white', border: 'none', cursor: 'pointer' }}>
            {signIn.isPending || signUp.isPending ? 'Loading...' : isSignUp ? 'Sign Up' : 'Sign In'}
          </button>
          <button type="button" onClick={() => setIsSignUp(!isSignUp)} style={{ padding: '0.75rem', borderRadius: '4px', backgroundColor: '#ddd', border: 'none', cursor: 'pointer' }}>
            Switch to {isSignUp ? 'Sign In' : 'Sign Up'}
          </button>
        </form>
      )}

      {signIn.isError && <div style={{ color: 'red', marginTop: '1rem' }}>Sign in failed</div>}
      {signUp.isError && <div style={{ color: 'red', marginTop: '1rem' }}>Sign up failed</div>}
    </div>
  );
}

function App() {
  return (
    <GoauthProvider client={client}>
      <AuthDemo />
    </GoauthProvider>
  );
}

export default App;