import { useState } from 'react';
import { useRouter } from 'next/router';
import { LogIn } from 'lucide-react';
import { api } from '../lib/api';

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState('admin@demo-corp.com');
  const [password, setPassword] = useState('demo1234');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const res = await api.post('/auth/login', { email, password });
      if (res.token) {
        localStorage.setItem('ora_token', res.token);
      }
      router.push('/');
    } catch (err) {
      setError(err.message || 'Login failed');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex items-center justify-center min-h-screen bg-gray-100">
      <div className="bg-white rounded-xl shadow-lg p-10 w-[380px]">
        <div className="text-center mb-6">
          <div className="mx-auto w-12 h-12 rounded-xl bg-[#714B67] flex items-center justify-center text-white font-bold text-lg mb-3">O</div>
          <h1 className="text-2xl font-bold tracking-widest text-gray-900">ORA</h1>
          <p className="text-gray-400 text-xs mt-1">Enterprise Resource Planning</p>
        </div>

        {error && (
          <div className="bg-red-50 text-red-700 px-3 py-2 rounded-lg text-sm mb-4">{error}</div>
        )}

        <form onSubmit={handleSubmit}>
          <div className="mb-4">
            <label className="block text-xs font-medium text-gray-600 mb-1">Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              className="w-full rounded-lg border border-gray-300 text-sm px-3 py-2.5 focus:border-[#714B67] focus:ring focus:ring-[#714B67]/20 outline-none"
            />
          </div>
          <div className="mb-5">
            <label className="block text-xs font-medium text-gray-600 mb-1">Password</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              className="w-full rounded-lg border border-gray-300 text-sm px-3 py-2.5 focus:border-[#714B67] focus:ring focus:ring-[#714B67]/20 outline-none"
            />
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full flex items-center justify-center gap-2 bg-[#714B67] text-white font-medium rounded-lg py-2.5 text-sm hover:bg-[#5D3E56] transition-colors disabled:opacity-50"
          >
            <LogIn size={16} />
            {loading ? 'Signing in…' : 'Sign In'}
          </button>
        </form>

        <p className="text-center mt-4 text-[11px] text-gray-400">
          Demo: admin@demo-corp.com / demo1234
        </p>
      </div>
    </div>
  );
}
