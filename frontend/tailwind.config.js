module.exports = {
  content: [
    "./src/**/*.{js,jsx,ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        bg: {
          page: '#191919',
          elevated: '#202020',
          soft: '#242424',
          hover: '#2b2b2b',
        },
        line: {
          default: '#303030',
          strong: '#3b3b3b',
        },
        text: {
          default: '#e6e6e6',
          muted: '#9d9d9d',
        },
        accent: {
          default: '#ffffff',
          text: '#151515',
        },
        status: {
          success: '#2ea66f',
          danger: '#db5e5e',
        },
      },
      fontFamily: {
        serif: ['Source Serif 4', 'serif'],
        sans: ['Manrope', 'sans-serif'],
        mono: ['IBM Plex Mono', 'monospace'],
      },
      borderRadius: {
        card: '10px',
      },
      boxShadow: {
        card: '0 0.5px 1px rgba(0, 0, 0, 0.2), 0 3px 8px rgba(0, 0, 0, 0.12)',
        'card-hover': '0 0.5px 2px rgba(0, 0, 0, 0.25), 0 6px 12px rgba(0, 0, 0, 0.15)',
      },
      transitionDuration: {
        '120': '120ms',
        '160': '160ms',
        '180': '180ms',
        '200': '200ms',
      },
      backdropFilter: {
        'blur-sm': 'blur(3px)',
        'blur-md': 'blur(8px)',
      },
    },
  },
  plugins: [],
}
