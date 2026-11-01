import type { criarRouter } from "./router";

// o tipo do router para Link e useNavigate; fora do router.tsx para ele caber nas 250 linhas
declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof criarRouter>;
  }
}
