import { cn } from "cn";
import { useId, useState, type ComponentType } from "react";

import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import {
  usePendenciasDaEquipe,
  type ItemPendente,
  type PessoaComPendencias,
} from "../api/pendencias-equipe";
import { Icone } from "./icones";
import { LinhaDeExemplo, LinhaPendente, LinkDaControladoria } from "./item-pendente";
import { pessoasDoExemplo, type PessoaDoExemplo } from "./pendencias-exemplo";
import { Grupo, VAZIO } from "./quadro";

const POR_PESSOA = 5;
const ABERTAS = 3;

type Linha = ComponentType<{ item: ItemPendente; hoje: string; agora: Date }>;
interface Comum {
  hoje: string;
  agora: Date;
  Linha: Linha;
}

// "Sem responsável" (sem usuarioId) sempre por último; o resto na ordem do servidor
function ordenar(pessoas: readonly PessoaComPendencias[]): PessoaComPendencias[] {
  return pessoas
    .filter((p) => p.total > 0)
    .sort((a, b) => Number(a.usuarioId === undefined) - Number(b.usuarioId === undefined));
}

function Itens(p: Comum & { itens: readonly ItemPendente[]; total: number }) {
  const [todos, setTodos] = useState(false);
  const resto = p.itens.length - POR_PESSOA;
  const lista = todos ? p.itens : p.itens.slice(0, POR_PESSOA);
  return (
    <>
      <ul>
        {lista.map((i) => (
          <p.Linha key={`${i.tipo}-${i.id}`} item={i} hoje={p.hoje} agora={p.agora} />
        ))}
      </ul>
      {!todos && resto > 0 && (
        <Button
          variante="fantasma"
          className="ml-1 h-7 px-2 text-xs"
          onClick={() => setTodos(true)}
        >
          Ver mais {resto}
        </Button>
      )}
      {todos && p.total > p.itens.length && (
        <p className="px-2 text-[11px] text-muted-foreground tabular-nums">
          Mostrando {p.itens.length} de {p.total}.
        </p>
      )}
    </>
  );
}

function Cabecalho(p: { pessoa: PessoaComPendencias; funcao?: string }) {
  const sem = p.pessoa.usuarioId === undefined;
  const { fatais } = p.pessoa;
  return (
    <>
      <span
        aria-hidden
        className={cn(
          "grid size-7 shrink-0 place-items-center rounded-full text-xs font-semibold",
          sem ? "bg-muted text-muted-foreground" : "inicial-pessoa",
        )}
      >
        {sem ? "?" : p.pessoa.nome.charAt(0).toUpperCase()}
      </span>
      <span className="min-w-0 flex-1 truncate text-sm font-semibold">
        {p.pessoa.nome}
        {p.funcao !== undefined && (
          <span className="font-normal text-muted-foreground"> · {p.funcao}</span>
        )}
      </span>
      {fatais > 0 && (
        <span className="shrink-0 text-[11px] font-semibold text-destructive">
          {fatais} {fatais === 1 ? "fatal" : "fatais"}
        </span>
      )}
      <span className="min-w-8 shrink-0 rounded-md bg-muted px-2 py-0.5 text-center text-xs font-semibold tabular-nums">
        {p.pessoa.total}
      </span>
    </>
  );
}

function Pessoa(p: Comum & { pessoa: PessoaComPendencias; aberta: boolean; funcao?: string }) {
  const [aberta, setAberta] = useState(p.aberta);
  const corpo = useId();
  return (
    <li className="py-1.5" aria-label={`Pendências de ${p.pessoa.nome}`}>
      <button
        type="button"
        aria-expanded={aberta}
        aria-controls={corpo}
        onClick={() => setAberta(!aberta)}
        className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <Icone
          nome="direita"
          className={cn("size-3.5 shrink-0 text-muted-foreground", aberta && "rotate-90")}
        />
        <Cabecalho pessoa={p.pessoa} funcao={p.funcao} />
      </button>
      {p.pessoa.usuarioId === undefined && (
        <p className="pl-[3.25rem] text-xs text-muted-foreground">
          Pastas sem advogado nem estagiário.{" "}
          <LinkDaControladoria>Delegue na controladoria</LinkDaControladoria>
        </p>
      )}
      <div id={corpo} hidden={!aberta} className="pl-5">
        {aberta && <Itens {...p} itens={p.pessoa.itens} total={p.pessoa.total} />}
      </div>
    </li>
  );
}

function Pessoas(p: Comum & { pessoas: readonly (PessoaComPendencias | PessoaDoExemplo)[] }) {
  return (
    <ul className="divide-y">
      {p.pessoas.map((pessoa, i) => (
        <Pessoa
          key={pessoa.usuarioId ?? "sem-responsavel"}
          {...p}
          pessoa={pessoa}
          aberta={i < ABERTAS}
          funcao={"funcao" in pessoa ? pessoa.funcao : undefined}
        />
      ))}
    </ul>
  );
}

// a prévia é lida no começo do dia: "vence hoje", nunca "Vencido"
function Exemplo(p: { hoje: string; admin: boolean }) {
  return (
    <div className="space-y-1">
      {!p.admin && <p className={VAZIO}>Nenhuma pendência para você agora.</p>}
      <p className="flex flex-wrap items-center gap-2 px-2 pt-1 text-xs text-muted-foreground">
        <span className="rounded border border-dashed px-1.5 text-[10px] font-semibold tracking-wide uppercase">
          Exemplo
        </span>
        Assim aparece quando a controladoria tiver responsáveis e pendências
      </p>
      <div aria-label="Exemplo de pendências" role="group" className="opacity-80">
        <Pessoas
          pessoas={pessoasDoExemplo(p.hoje)}
          hoje={p.hoje}
          agora={new Date(`${p.hoje}T00:00:00-03:00`)}
          Linha={LinhaDeExemplo}
        />
      </div>
    </div>
  );
}

function Falha({ aoTentar }: { aoTentar: () => void }) {
  return (
    <div role="alert" className="flex flex-wrap items-center gap-2 px-2">
      <p className="text-sm text-destructive">Não deu para carregar as pendências da equipe.</p>
      <Button variante="contorno" className="h-7 px-2 text-xs" onClick={aoTentar}>
        Tentar de novo
      </Button>
    </div>
  );
}

function Conteudo(p: {
  admin: boolean;
  hoje: string;
  agora: Date;
  pessoas: PessoaComPendencias[];
}) {
  const comum = { hoje: p.hoje, agora: p.agora, Linha: LinhaPendente };
  if (p.pessoas.length === 0) return <Exemplo hoje={p.hoje} admin={p.admin} />;
  if (p.admin) return <Pessoas {...comum} pessoas={p.pessoas} />;
  const minhas = p.pessoas[0] as PessoaComPendencias;
  return <Itens {...comum} itens={minhas.itens} total={minhas.total} />;
}

// spec 096: o que cada um tem para fazer, item a item, da controladoria e das tarefas
export function PendenciasPorPessoa(p: { admin: boolean; hoje: string }) {
  const consulta = usePendenciasDaEquipe();
  const [agora] = useState(() => new Date());
  const pessoas = ordenar(consulta.data?.pessoas ?? []);
  const titulo = p.admin ? "Pendências por pessoa" : "Minhas pendências";
  const total = consulta.data === undefined ? undefined : pessoas.reduce((s, x) => s + x.total, 0);
  return (
    <Grupo titulo={titulo} contagem={total}>
      {consulta.isPending ? (
        <Carregando rotulo="Carregando as pendências">
          <Esqueleto className="h-10" />
          <Esqueleto className="mt-2 h-10" />
        </Carregando>
      ) : consulta.isError ? (
        <Falha aoTentar={() => void consulta.refetch()} />
      ) : (
        <Conteudo admin={p.admin} hoje={p.hoje} agora={agora} pessoas={pessoas} />
      )}
    </Grupo>
  );
}
