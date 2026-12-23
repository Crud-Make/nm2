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
  if (isPending) return <Esqueleto className="h-8" />;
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
    <section
      aria-label="Novidades do Caco"
      className="flex h-8 items-center gap-2 rounded-md border bg-card pr-1 pl-2.5 text-xs"
    >
      <h2 className="shrink-0 font-semibold">
        Novidades do Caco
        <span className="ml-1 font-normal text-muted-foreground tabular-nums">
          {itens.length}
        </span>
      </h2>
      <ListaDeNovidades itens={itens.slice(0, 10)} aoAbrir={aoAbrir} />
      <Limpar aoLimpar={() => marcarNovidadesVistas(usuarioId, "limpo")} />
    </section>
  );
}

function Limpar({ aoLimpar }: { aoLimpar: () => void }) {
  return (
    <button
      type="button"
      onClick={aoLimpar}
      className="h-6 shrink-0 rounded px-2 text-muted-foreground hover:bg-pairar hover:text-foreground"
    >
      Limpar
    </button>
  );
}

// numa linha só, uma ao lado da outra; as que não cabem ficam na rolagem lateral (spec 098)
function ListaDeNovidades({
  itens,
  aoAbrir,
}: {
  itens: Novidade[];
  aoAbrir: (id: string) => void;
}) {
  return (
    <ul className="flex min-w-0 flex-1 items-center gap-1 overflow-x-auto [scrollbar-width:none]">
      {itens.map((n) => (
        <li key={n.id} className="shrink-0">
          <button
            type="button"
            onClick={() => aoAbrir(n.clienteId)}
            className="flex h-6 items-center gap-1.5 rounded border-l-2 border-primary/60 bg-muted/60 px-2 text-left hover:bg-pairar"
          >
            <span>
              {n.resumo} em{" "}
              <strong className="font-medium">{n.clienteNome}</strong>
            </span>
            <time
              dateTime={n.criadaEm}
              className="text-muted-foreground tabular-nums"
            >
              {hora(n.criadaEm)}
            </time>
          </button>
        </li>
      ))}
    </ul>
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
    if (ultima.current !== undefined && topo.criadaEm > ultima.current)
      setAviso(topo);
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
