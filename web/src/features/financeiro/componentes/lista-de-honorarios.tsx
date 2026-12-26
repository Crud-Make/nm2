import { useDeferredValue, useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useHonorarios, type Honorario } from "../api/honorarios";
import { CartaoDoHonorario } from "./cartao-do-honorario";
import { NovoHonorario } from "./novo-honorario";
import { Icone } from "./icones";

export function ListaDeHonorarios({
  admin,
  parcela,
  buscaInicial = "",
}: {
  admin: boolean;
  parcela?: string;
  buscaInicial?: string;
}) {
  const [texto, setTexto] = useState(buscaInicial);
  const busca = useDeferredValue(texto.trim());
  const lista = useHonorarios(busca);
  const itens = lista.data?.pages.flatMap((p) => p.itens) ?? [];
  const total = lista.data?.pages.at(-1)?.total;
  const [novo, setNovo] = useState(false);
  return (
    <section className="flex flex-col gap-2 rounded-md border bg-card p-3">
      <Cabecalho
        texto={texto}
        aoBuscar={setTexto}
        subtitulo={subtitulo(lista.isPending, total, busca)}
        aoNovo={() => setNovo(true)}
      />
      {novo && <NovoHonorario aoFechar={() => setNovo(false)} />}
      <Corpo
        admin={admin}
        parcela={parcela}
        pendente={lista.isPending}
        erro={lista.isError}
        aoTentar={() => void lista.refetch()}
        itens={itens}
        busca={busca}
        temMais={lista.hasNextPage === true}
        carregandoMais={lista.isFetchingNextPage}
        aoMais={() => void lista.fetchNextPage()}
      />
    </section>
  );
}

function subtitulo(pendente: boolean, total: number | undefined, busca: string): string {
  if (pendente || total === undefined) return "carregando";
  if (total === 0 && busca !== "") return "nenhum resultado para esta busca";
  return `${total} ${total === 1 ? "contrato" : "contratos"}`;
}

function Cabecalho({
  texto,
  aoBuscar,
  subtitulo: sub,
  aoNovo,
}: {
  texto: string;
  aoBuscar: (valor: string) => void;
  subtitulo: string;
  aoNovo: () => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary ring-1 ring-primary/20 ring-inset">
        <Icone nome="contrato" />
      </span>
      <div className="min-w-0 flex-1">
        <h2 className="text-sm leading-tight font-semibold">Honorários</h2>
        <p className="text-xs text-muted-foreground">{sub}</p>
      </div>
      <div className="relative w-full sm:w-64">
        <Icone
          nome="busca"
          className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          type="search"
          aria-label="Buscar cliente"
          placeholder="Buscar cliente..."
          value={texto}
          onChange={(evento) => aoBuscar(evento.target.value)}
          className="h-8 pl-8 text-[13px]"
        />
      </div>
      <Button onClick={aoNovo} className="h-8 text-[13px]">
        Novo honorário
      </Button>
    </div>
  );
}

interface CorpoProps {
  admin: boolean;
  parcela?: string;
  pendente: boolean;
  erro: boolean;
  aoTentar: () => void;
  itens: Honorario[];
  busca: string;
  temMais: boolean;
  carregandoMais: boolean;
  aoMais: () => void;
}

function Corpo({
  admin,
  parcela,
  pendente,
  erro,
  aoTentar,
  itens,
  busca,
  temMais,
  carregandoMais,
  aoMais,
}: CorpoProps) {
  if (pendente) return <Esqueletos />;
  if (erro) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os honorários. Tente de novo."
        aoTentar={aoTentar}
      />
    );
  }
  if (itens.length === 0 && busca === "") return <Vazio />;
  if (itens.length === 0) return <SemResultado />;
  return (
    <div className="flex flex-col gap-2">
      <ul className="divide-y overflow-hidden rounded-md border">
        {itens.map((h) => (
          <li key={h.id}>
            <CartaoDoHonorario honorario={h} admin={admin} destaque={parcela} />
          </li>
        ))}
      </ul>
      {temMais && (
        <Button variante="contorno" className="h-8 text-[13px]" onClick={aoMais} disabled={carregandoMais}>
          {carregandoMais ? "Carregando..." : "Ver mais contratos"}
        </Button>
      )}
    </div>
  );
}

function Vazio() {
  return (
    <div className="rounded-lg bg-muted/40 p-4">
      <p className="text-sm">Nenhum honorário cadastrado ainda.</p>
    </div>
  );
}

function SemResultado() {
  return (
    <p className="rounded-lg bg-muted/40 p-3 text-xs text-muted-foreground">
      Nenhum cliente com esse nome. Tente outro trecho.
    </p>
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando honorários">
      <div className="flex flex-col gap-2">
        <Esqueleto className="h-10" />
        <Esqueleto className="h-10" />
        <Esqueleto className="h-10" />
      </div>
    </Carregando>
  );
}
