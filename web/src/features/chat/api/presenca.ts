import { skipToken, useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// "Fulano está digitando…" some depois de 3,5 s sem aviso novo (spec 041, item 25)
export const DIGITANDO_MS = 3_500;
// o servidor aceita um aviso a cada 3 s por usuário e conversa (decisão 016)
const INTERVALO_AVISO_MS = 3_000;

// quem está digitando em cada conversa: usuarioId -> hora do último aviso.
// O SSE (useTempoReal) escreve aqui com setQueryData; não há rota para reler.
export const chaveDigitando = (conversaId: string) => ["chat", "digitando", conversaId] as const;
export type Digitando = Record<string, number>;

export function useOnline() {
  return useQuery({
    queryKey: ["chat", "online"],
    queryFn: async () =>
      new Set(exigir(await cliente.GET("/v1/chat/online"), "ver quem está online").usuarioIds),
  });
}

// ids de quem digitou nos últimos 3,5 s, sem a própria pessoa
export function quemDigita(mapa: Digitando | undefined, euId: string, agora: number): string[] {
  return Object.entries(mapa ?? {})
    .filter(([id, em]) => id !== euId && agora - em < DIGITANDO_MS)
    .map(([id]) => id);
}

export function useDigitando(conversaId: string, euId: string): string[] {
  const q = useQuery<Digitando>({ queryKey: chaveDigitando(conversaId), queryFn: skipToken });
  // o relógio anda quando o aviso mais antigo vence; aviso novo é sempre mais novo que ele
  const [agora, setAgora] = useState(() => Date.now());
  const ativos = quemDigita(q.data, euId, agora);
  const vence = Math.min(...ativos.map((id) => (q.data?.[id] ?? 0) + DIGITANDO_MS));
  useEffect(() => {
    if (!Number.isFinite(vence)) return;
    const espera = setTimeout(() => setAgora(Date.now()), Math.max(vence - Date.now(), 0));
    return () => clearTimeout(espera);
  }, [vence]);
  return ativos;
}

// avisa no máximo um a cada 3 s; falha (429, rede) não importa: perder o aviso não tem dano
export function useAvisarDigitando(conversaId: string): () => void {
  const ultimo = useRef(0);
  return () => {
    const agora = Date.now();
    if (agora - ultimo.current < INTERVALO_AVISO_MS) return;
    ultimo.current = agora;
    void cliente
      .POST("/v1/chat/conversas/{id}/digitando", { params: { path: { id: conversaId } } })
      .catch(() => undefined);
  };
}
