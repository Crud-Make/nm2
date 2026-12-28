import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { ehStatus } from "@/api/erro";
import { escutarErrosDaJanela } from "@/api/erros-front";

import "@fontsource/plus-jakarta-sans/400.css";
import "@fontsource/plus-jakarta-sans/400-italic.css";
import "@fontsource/plus-jakarta-sans/500.css";
import "@fontsource/plus-jakarta-sans/600.css";
import "@fontsource/plus-jakarta-sans/700.css";
import "@fontsource/plus-jakarta-sans/800.css";
import "./estilos.css";
import { esquecerSemAcesso } from "./perda-de-acesso";
import { criarRouter } from "./router";
import { iniciarTema } from "./use-tema";

// 401 em qualquer rota é sessão perdida: limpa a sessão e volta ao login (spec 002)
function aoPerderSessao(erro: unknown) {
  if (!ehStatus(erro, 401)) return;
  queryClient.setQueryData(["sessao"], null);
  void router.navigate({ to: "/login" });
}

const queryClient: QueryClient = new QueryClient({
  queryCache: new QueryCache({
    onError: (erro, consulta) => {
      aoPerderSessao(erro);
      esquecerSemAcesso(erro, consulta);
    },
  }),
  mutationCache: new MutationCache({
    onError: (erro, _variaveis, _contexto, mutacao) => {
      if (mutacao.meta?.ignorar401 !== true) aoPerderSessao(erro);
    },
  }),
});
const router = criarRouter(queryClient);

async function iniciar() {
  iniciarTema();
  escutarErrosDaJanela();
  if (import.meta.env.VITE_MOCK === "1") {
    const { iniciarMocks } = await import("./mocks");
    await iniciarMocks();
  }
  const elemento = document.getElementById("raiz");
  if (elemento === null) {
    throw new Error("index.html sem o elemento #raiz");
  }
  createRoot(elemento).render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </StrictMode>,
  );
}

void iniciar();
