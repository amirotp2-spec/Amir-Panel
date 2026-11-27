export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        base: '#04060c',
        panel: '#0a0e1a',
        panel2: '#0e1424',
        line: 'rgba(148,163,184,0.12)',
        accent: {
          DEFAULT: '#3b82f6',
          bright: '#38bdf8',
          soft: 'rgba(59,130,246,0.15)',
        },
        ok: '#22c55e',
        warn: '#f59e0b',
        err: '#ef4444',
        muted: '#8b98ad',
        txt: '#e6ebf4',
      },
      fontFamily: {
        sans: ['Vazirmatn', 'Inter', 'ui-sans-serif', 'system-ui', 'sans-serif'],
      },
      boxShadow: {
        glow: '0 0 32px rgba(59,130,246,0.18)',
        card: '0 8px 30px rgba(0,0,0,0.35)',
      },
    },
  },
  plugins: [],
}
