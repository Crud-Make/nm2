import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEventosDePermissao } from "../api/eventos";
import type { EventoDePermissao } from "../api/tipos";
import { dataEHora, nomeDoUsuario } from "../formatacao";
import { mudancas, ORIGENS } from "../mudancas";

interface Props {
  id: string;
  registro: string | undefined;
  aoFiltrar: (idExterno: string | undefined) => void;
}

// quem mudou o quê e quando; só leitura, nada aqui altera a trilha (spec 094, Fase 2 complementar)
export function HistoricoDePermissoes({ id, registro, aoFiltrar }: Props) {
  return (
    <section className="space-y-2 border-t pt-3" aria-label="Histórico de alterações">
      <h4 className="text-sm font-semibold">Histórico de alterações</h4>
      <FiltroDoRegistro key={registro ?? ""} registro={registro} aoFiltrar={aoFiltrar} />
      <Eventos id={id} registro={registro} />
    </section>
  );
}

function FiltroDoRegistro({ registro, aoFiltrar }: Omit<Props, "id">) {
  const [texto, setTexto] = useState(registro ?? "");
  const aplicar = () => aoFiltrar(texto.trim() === "" ? undefined : texto.trim());
  return (
    <form
      className="flex flex-wrap items-center gap-2 text-sm"
      onSubmit={(e) => {
        e.preventDefault();
        aplicar();
      }}
    >
      <Input
        aria-label="ID do ClickUp do registro"
        placeholder="ID do ClickUp do registro"
        className="h-8 w-56"
        maxLength={40}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      <Button type="submit" variante="contorno" className="h-8">
        Filtrar
      </Button>
      {registro !== undefined && (
        <Button variante="fantasma" className="h-8" onClick={() => aoFiltrar(undefined)}>
          Ver todos os registros
        </Button>
      )}
    </form>
  );
}

function Eventos({ id, registro }: { id: string; registro: string | undefined }) {
  const lista = useEventosDePermissao(id, registro);
  if (lista.isPending)
    return (
      <Carregando rotulo="Lendo o histórico de alterações">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  if (lista.isError)
    return <EstadoErro mensagem={lista.error.message} aoTentar={() => void lista.refetch()} />;
  const eventos = lista.data.pages.flatMap((p) => p.itens);
  if (eventos.length === 0)
    return (
      <EstadoVazio
        titulo={
          registro === undefined
            ? "Nenhuma alteração de permissão nesta fotografia"
            : `Nenhuma alteração de permissão no registro ${registro}`
        }
      />
    );
  return (
    <div className="space-y-2">
      <ol className="divide-y text-sm">
        {eventos.map((e) => (
          <Evento key={e.id} e={e} />
        ))}
      </ol>
      {lista.hasNextPage && <CarregarMais lista={lista} />}
    </div>
  );
}

function Evento({ e }: { e: EventoDePermissao }) {
  const linhas = mudancas(e.antes, e.depois);
  return (
    <li className="py-1.5">
      <p>
        <span className="tabular-nums">{dataEHora(e.em)}</span> ·{" "}
        <span className="font-medium">{nomeDoUsuario(e.por, e.porNome)}</span> · {ORIGENS[e.origem]}{" "}
        · <span className="font-mono text-xs">{e.idExterno}</span>
      </p>
      <ul className="text-muted-foreground">
        {(linhas.length > 0 ? linhas : ["Nenhuma dimensão mudou"]).map((m) => (
          <li key={m}>{m}</li>
        ))}
      </ul>
    </li>
  );
}

function CarregarMais({ lista }: { lista: ReturnType<typeof useEventosDePermissao> }) {
  return (
    <Button
      variante="contorno"
      className="h-8"
      disabled={lista.isFetchingNextPage}
      onClick={() => void lista.fetchNextPage()}
    >
      {lista.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
    </Button>
  );
}
