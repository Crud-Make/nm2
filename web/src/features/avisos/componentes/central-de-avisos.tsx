import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAvisos, useResolverTodosOsAvisos, type Aviso, type StatusDoAviso } from "../api/avisos";
import { LinhaDoAviso } from "./linha-do-aviso";

const abas: { status: StatusDoAviso; rotulo: string }[] = [
  { status: "aberto", rotulo: "Abertos" },
  { status: "resolvido", rotulo: "Resolvidos" },
];

interface Props {
  aoAbrir: (rota: string) => void;
  decisaoDaProposta?: (aviso: Aviso) => ReactNode;
}

export function CentralDeAvisos({ aoAbrir, decisaoDaProposta }: Props) {
  const [status, setStatus] = useState<StatusDoAviso>("aberto");
  const consulta = useAvisos(status);
  const resolverTodos = useResolverTodosOsAvisos();
  const comItens = consulta.isSuccess && consulta.data.length > 0;
  return (
    <main className="max-w-5xl space-y-3 pagina">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="titulo-pagina">Central de avisos</h1>
        {status === "aberto" && comItens && (
          <Button
            variante="contorno"
            tamanho="compacto"
            disabled={resolverTodos.isPending}
            onClick={() => resolverTodos.mutate()}
          >
            Resolver todos
          </Button>
        )}
      </div>
      <Abas status={status} aoMudar={setStatus} />
      {resolverTodos.isError && (
        <p role="alert" className="text-sm text-destructive">
          Alguns avisos podem não ter sido resolvidos; confira a lista
        </p>
      )}
      <Lista
        consulta={consulta}
        status={status}
        aoAbrir={aoAbrir}
        decisaoDaProposta={decisaoDaProposta}
      />
    </main>
  );
}

function Abas({
  status: atual,
  aoMudar,
}: {
  status: StatusDoAviso;
  aoMudar: (s: StatusDoAviso) => void;
}) {
  return (
    <div role="tablist" className="flex gap-1 border-b">
      {abas.map((aba) => (
        <button
          key={aba.status}
          type="button"
          role="tab"
          aria-selected={atual === aba.status}
          onClick={() => aoMudar(aba.status)}
          className="-mb-px border-b-2 border-transparent px-3 py-1.5 text-sm text-muted-foreground hover:text-foreground aria-selected:border-foreground aria-selected:font-medium aria-selected:text-foreground"
        >
          {aba.rotulo}
        </button>
      ))}
    </div>
  );
}

interface PropsDaLista extends Props {
  consulta: ReturnType<typeof useAvisos>;
  status: StatusDoAviso;
}

function Lista({ consulta, status, aoAbrir, decisaoDaProposta }: PropsDaLista) {
  return consulta.isPending ? (
    <Carregando rotulo="Lendo os avisos">
      <Esqueleto className="h-40 w-full" />
    </Carregando>
  ) : consulta.isError ? (
    <EstadoErro mensagem="Não foi possível carregar" aoTentar={() => void consulta.refetch()} />
  ) : consulta.data.length === 0 ? (
    <EstadoVazio titulo={status === "aberto" ? "Nenhum aviso aberto" : "Nenhum aviso resolvido"} />
  ) : (
    <ul className="divide-y">
      {consulta.data.map((aviso) => (
        <LinhaDoAviso
          key={aviso.id}
          aviso={aviso}
          aoAbrir={aoAbrir}
          extra={decisaoDaProposta?.(aviso)}
        />
      ))}
    </ul>
  );
}
