import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useBloqueios, type Bloqueio } from "../../api/importacoes";
import { LinkDoClickUp } from "./link-do-clickup";
import { MOTIVOS_DO_BLOQUEIO, NOME_DO_BLOQUEADO, contar } from "./textos";

const ABERTOS = 10;

// o que não entrou e por quê, sem o nome do item (spec 102, cenário 9)
export function Bloqueios({ id }: { id: string }) {
  const consulta = useBloqueios(id);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando o que ficou de fora">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o que ficou de fora."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return <PorMotivo {...consulta.data} />;
}

function PorMotivo({ itens, total }: { itens: Bloqueio[]; total: number }) {
  if (itens.length === 0) {
    return (
      <p className="text-[13px] text-muted-foreground">
        Nenhum item privado ou sem confirmação de acesso ficou de fora.
      </p>
    );
  }
  return (
    <section aria-label="O que fica de fora" className="flex flex-col gap-4">
      <header className="flex flex-col gap-1">
        <h3 className="text-[14px] font-semibold">O que fica de fora</h3>
        <p className="text-[13px] text-muted-foreground">
          O nome não aparece porque nem todos aqui têm acesso ao item. O link abre no ClickUp só
          para quem tem.
        </p>
      </header>
      {MOTIVOS_DO_BLOQUEIO.map((m) => (
        <Grupo key={m.motivo} {...m} itens={itens.filter((b) => b.motivo === m.motivo)} />
      ))}
      {total > itens.length && (
        <p className="text-[13px] text-muted-foreground tabular-nums">
          Mostrando {itens.length} de {total.toLocaleString("pt-BR")}.
        </p>
      )}
    </section>
  );
}

interface GrupoProps {
  titulo: string;
  explica: string;
  itens: Bloqueio[];
}

function Grupo({ titulo, explica, itens }: GrupoProps) {
  const [todos, setTodos] = useState(false);
  if (itens.length === 0) return null;
  const resto = itens.length - ABERTOS;
  return (
    <div role="group" aria-label={titulo} className="flex flex-col gap-1">
      <h4 className="text-[13px] font-semibold">
        {titulo} <span className="font-normal tabular-nums">({itens.length})</span>
      </h4>
      <p className="text-[13px] text-muted-foreground">{explica}</p>
      <ul className="text-[13px]">
        {(todos ? itens : itens.slice(0, ABERTOS)).map((b) => (
          <Item key={`${b.tipo}:${b.idExterno}`} bloqueio={b} />
        ))}
      </ul>
      {!todos && resto > 0 && (
        <Button
          variante="contorno"
          tamanho="compacto"
          className="self-start"
          onClick={() => setTodos(true)}
        >
          Mostrar mais {resto}
        </Button>
      )}
    </div>
  );
}

function Item({ bloqueio: b }: { bloqueio: Bloqueio }) {
  return (
    <li className="flex min-h-8 flex-wrap items-center gap-x-3 border-b py-1 last:border-b-0">
      <span className="min-w-0 flex-1 break-words">
        {NOME_DO_BLOQUEADO[b.tipo]}
        {b.espaco !== "" && ` no espaço ${b.espaco}`}
        {b.tarefas > 0 && (
          <span className="text-muted-foreground tabular-nums">
            {" · "}
            {contar(b.tarefas, "tarefa fica de fora junto", "tarefas ficam de fora junto")}
          </span>
        )}
      </span>
      <LinkDoClickUp url={b.url} />
    </li>
  );
}
