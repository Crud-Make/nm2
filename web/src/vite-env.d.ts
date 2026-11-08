interface ImportMetaEnv {
  // "1" só em `pnpm dev:mock` (.env.mock): liga os mocks do MSW
  readonly VITE_MOCK?: string;
  // a site key pública do Turnstile, só para formulário com captcha (decisão 027)
  readonly VITE_TURNSTILE_SITE_KEY?: string;
}
