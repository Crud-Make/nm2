import { useQueryClient, type QueryCache } from "@tanstack/react-query";
import { useState } from "react";

// resposta começada e não enviada, por pessoa e conversa. Só na memória da página, nunca no
// navegador: texto de cliente é dado pessoal
const rascunhos = new Map<string, string>();

// sair e sessão expirada passam os dois por ["sessao"] = null
const vigiados = new WeakSet<QueryCache>();
function apagarNoFimDaSessao(cache: QueryCache) {
  if (vigiados.has(cache)) return;
  vigiados.add(cache);
  cache.subscribe(({ query }) => {
    if (query.queryKey[0] === "sessao" && query.state.data === null) rascunhos.clear();
  });
}

export function useRascunho(euId: string, conversaId: string) {
  const cache = useQueryClient().getQueryCache();
  const chave = `${euId}/${conversaId}`;
  const [texto, setTexto] = useState(() => rascunhos.get(chave) ?? "");
  function mudar(novo: string) {
    setTexto(novo);
    if (novo === "") {
      rascunhos.delete(chave);
      return;
    }
    apagarNoFimDaSessao(cache);
    rascunhos.set(chave, novo);
  }
  return [texto, mudar] as const;
}
