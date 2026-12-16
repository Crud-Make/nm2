import { useEffect, useRef, useState } from "react";

import { EstadoErro, Esqueleto } from "@/ui/estado";

import {
  marcarNovidadesVistas,
  useNovidades,
  useVistoEm,
  type Novidade,
} from "../api/novidades";

const hora = (iso: string) =>
  new Date(iso).toLocaleString("pt-BR", {
    day: "2-digit",
    month: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });

// faixa "Novidades do Caco" no topo da Controladoria; cada item leva à pasta
export function NovidadesDoCaco({
  aoAbrir,
  usuarioId,
}: {
  aoAbrir: (id: string) => void;
  usuarioId: string;
}) {
  const { data, isPending, isError, refetch } = useNovidades();
  const limpoEm = useVistoEm(usuarioId, "limpo");
  if (isPending) return <Esqueleto className="h-16" />;
  if (isError)
    return (
      <EstadoErro
        mensagem="Não deu para carregar as novidades do Caco."
        aoTentar={() => void refetch()}
      />
    );
  const itens = data.filter((n) => n.criadaEm > limpoEm);
  if (itens.length === 0) return null;
  return (
    <section aria-label="Novidades do Caco" className="rounded-md border p-3">
      <div className="mb-2 flex items-center justify-between">
        <h2 className="text-sm font-medium">Novidades do Caco</h2>
        <button
          type="button"
          onClick={() => marcarNovidadesVistas(usuarioId, "limpo")}
          className="text-xs text-muted-foreground hover:underline"
        >
          Limpar
        </button>
      </div>
      <ul className="max-h-40 space-y-1 overflow-y-auto text-sm">
        {itens.slice(0, 10).map((n) => (
          <li key={n.id}>
            <button
              type="button"
              onClick={() => aoAbrir(n.clienteId)}
              className="flex w-full justify-between gap-3 rounded px-1 text-left hover:bg-muted"
            >
              <span>
                {n.resumo} em <strong>{n.clienteNome}</strong>
              </span>
              <time dateTime={n.criadaEm} className="shrink-0 text-muted-foreground">
                {hora(n.criadaEm)}
              </time>
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

// aviso discreto quando chega novidade com a pessoa no sistema (polling de 30 s)
export function AvisoDeNovidades() {
  const { data } = useNovidades();
  const ultima = useRef<string | undefined>(undefined);
  const [aviso, setAviso] = useState<Novidade>();
  useEffect(() => {
    const topo = data?.[0];
    if (topo === undefined) return;
    if (ultima.current !== undefined && topo.criadaEm > ultima.current) setAviso(topo);
    ultima.current = topo.criadaEm;
  }, [data]);
  useEffect(() => {
    if (aviso === undefined) return;
    const t = setTimeout(() => setAviso(undefined), 6000);
    return () => clearTimeout(t);
  }, [aviso]);
  if (aviso === undefined) return null;
  return (
    <div
      role="status"
      className="fixed right-4 bottom-4 z-50 max-w-sm rounded-md border bg-background p-3 text-sm shadow"
    >
      Controladoria: {aviso.resumo} em <strong>{aviso.clienteNome}</strong>
    </div>
  );
}
