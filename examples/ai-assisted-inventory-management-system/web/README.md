# Web

Next.js stub. Screens are T-04, T-05, and T-06.

- Versions: Next.js 16.4.6, React 19.3.1, TypeScript 5.9.3, Tailwind CSS 4.3.5. Package manager: pnpm.
- Copy `.env.example` to `.env`.
- `src/lib/config.ts` is the only file that reads env.
- `src/lib/logger.ts` is the only logger.
- `next.config.ts` sets `output: "standalone"`.
- The site is the installable phone app. T-04 adds the manifest, both icons, and registers `public/sw.js`. The worker does not cache stock.
