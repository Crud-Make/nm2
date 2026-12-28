import { useRef } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConflitos, useResolverConflito, type Conflito } from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { LinkDoClickUp } from "./link-do-clickup";
import { ROTULO_DO_CAMPO } from "./rotulo-do-campo";
import { contar } from "./textos";

interface Props {
  aoAbrirTarefa: (id: string) => void;
}

// tarefas mudadas nos dois lados: nada foi gravado, a pessoa decide (spec 102, cenário 10)
export function Conflitos({ aoAbrirTarefa }: Props) {
  const consulta = useConflitos();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando os conflitos">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os conflitos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return <Lista {...consulta.data} aoAbrirTarefa={aoAbrirTarefa} />;
}

function Lista({ itens, total, aoAbrirTarefa }: Props & { itens: Conflito[]; total: number }) {
  const titulo = useRef<HTMLHeadingElement>(null);
  if (itens.length === 0) return null;
  return (
    <section aria-label="Conflitos" className="flex flex-col gap-4">
      <header className="flex flex-col gap-1">
        <h3 ref={titulo} tabIndex={-1} className="text-[14px] font-semibold tabular-nums">
          {contar(total, "tarefa mudou", "tarefas mudaram")} no NM e no ClickUp
        </h3>
        <p className="text-[13px] text-muted-foreground">
          Quando os dois lados mudam, nada é gravado. Ajuste no NM o que quiser e marque como
          resolvido: a tarefa fica como está em cada lado e só volta aqui se mudar de novo nos dois.
        </p>
        {total > itens.length && (
          <p className="text-[13px] text-muted-foreground tabular-nums">
            Mostrando as {itens.length} mais recentes.
          </p>
        )}
      </header>
      <ul className="flex flex-col gap-5">
        {itens.map((c) => (
          <Item
            key={c.id}
            conflito={c}
            aoAbrirTarefa={aoAbrirTarefa}
            // o item some da lista: o foco volta ao título em vez de se perder
            aoResolver={() => titulo.current?.focus()}
          />
        ))}
      </ul>
    </section>
  );
}

interface ItemProps extends Props {
  conflito: Conflito;
  aoResolver: () => void;
}

function Item({ conflito: c, aoAbrirTarefa, aoResolver }: ItemProps) {
  const resolver = useResolverConflito();
  return (
    <li className="flex flex-col gap-2 border-t pt-3">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 text-[13px]">
        {c.apagadaNoNm ? (
          <span className="font-medium break-words">
            {c.titulo} <span className="font-normal text-atencao">apagada no NM</span>
          </span>
        ) : (
          <button
            type="button"
            onClick={() => aoAbrirTarefa(c.tarefaId)}
            className="min-w-0 text-left font-medium break-words text-primary underline underline-offset-2"
          >
            {c.titulo}
          </button>
        )}
        <LinkDoClickUp url={c.url} />
      </div>
      {c.campos.length > 0 && <Campos titulo={c.titulo} campos={c.campos} />}
      <Button
        variante="contorno"
        className="self-start"
        aria-label={`Marcar como resolvido: ${c.titulo}`}
        disabled={resolver.isPending}
        onClick={() => resolver.mutate(c.id, { onSuccess: aoResolver })}
      >
        {resolver.isPending ? "Marcando…" : "Marcar como resolvido"}
      </Button>
      <ErroPerto
        texto={
          resolver.isError ? "Não foi possível marcar como resolvido. Tente de novo." : undefined
        }
      />
    </li>
  );
}

function Campos({ titulo, campos }: Pick<Conflito, "titulo" | "campos">) {
  return (
    <table aria-label={`Diferenças em ${titulo}`} className="w-full table-fixed text-[13px]">
      <thead>
        <tr className="border-b text-left text-xs text-muted-foreground [&>th]:py-1 [&>th]:font-normal">
          <th scope="col" className="w-26">
            Campo
          </th>
          <th scope="col">No NM</th>
          <th scope="col">No ClickUp</th>
        </tr>
      </thead>
      <tbody>
        {campos.map((c) => (
          <tr key={c.campo} className="border-b align-top last:border-b-0">
            <th scope="row" className="py-1.5 pr-2 text-left font-normal break-words text-texto-2">
              {ROTULO_DO_CAMPO[c.campo]}
            </th>
            <Valor texto={c.noNm} />
            <Valor texto={c.noClickUp} />
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Valor({ texto }: { texto: string }) {
  return (
    <td className="py-1.5 pr-2 break-words whitespace-pre-wrap">
      {texto === "" ? <span className="text-muted-foreground">sem valor</span> : texto}
    </td>
  );
}
