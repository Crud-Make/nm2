interface ImportMetaEnv {
  // "1" só em `pnpm dev:mock` (.env.mock): liga os mocks do MSW
  readonly VITE_MOCK?: string;
}
