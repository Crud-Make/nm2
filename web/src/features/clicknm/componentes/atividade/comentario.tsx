import { useState } from "react";

import { Button } from "@/ui/button";

import type { Comentario } from "../../api/atividade";
import { useRespostas } from "../../api/comentarios";
import { LinkDoAnexo } from "../anexos/link-do-anexo";
import { AcoesDoComentario } from "./acoes-do-comentario";
import { Compositor } from "./compositor";
import { EdicaoDoComentario } from "./edicao-do-comentario";
import { dataHora } from "./formato";
import { ReacoesDoComentario } from "./reacoes-do-comentario";

interface Props {
  c: Comentario;
  euId: string;
  nomeDe: (id: string) => string;
}

function Situacao({ c }: { c: Comentario }) {
  if (c.atribuidoA === undefined && c.resolvidoEm === undefined) return null;
  return (
    <p className="text-xs text-texto-2">
      {c.atribuidoA !== undefined && <span>Atribuído a {c.atribuidoA.nome}</span>}
      {c.resolvidoEm !== undefined && (
        <span className="ml-2 text-emerald-600 dark:text-emerald-400">
          Resolvido{c.resolvidoPor ? ` por ${c.resolvidoPor.nome}` : ""} em{" "}
          {dataHora(c.resolvidoEm)}
        </span>
      )}
    </p>
  );
}

function ListaDeRespostas({ c, euId, nomeDe }: Props) {
  const q = useRespostas(c.tarefaId, c.id, (c.respostas ?? 0) > 0);
  if ((c.respostas ?? 0) === 0) return null;
  if (q.isPending)
    return (
      <p role="status" className="text-xs text-muted-foreground">
        Carregando respostas…
      </p>
    );
  if (q.isLoadingError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar as respostas.{" "}
        <button type="button" className="underline" onClick={() => void q.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  return q.data.map((r) => <ComentarioDaTarefa key={r.id} c={r} euId={euId} nomeDe={nomeDe} />);
}

// resposta é de um nível: abre a lista e o campo de responder embaixo do comentário de cima
function Respostas(p: Props) {
  const [aberto, setAberto] = useState(false);
  const total = p.c.respostas ?? 0;
  if (!aberto) {
    const rotulo =
      total === 0 ? "Responder" : total === 1 ? "Ver 1 resposta" : `Ver ${total} respostas`;
    return (
      <Button
        variante="fantasma"
        className="h-7 self-start px-2 text-xs"
        onClick={() => setAberto(true)}
      >
        {rotulo}
      </Button>
    );
  }
  return (
    <div className="ml-4 flex flex-col gap-2 border-l pl-3">
      <ListaDeRespostas {...p} />
      <Compositor tarefaId={p.c.tarefaId} paiId={p.c.id} />
      <Button
        variante="fantasma"
        className="h-7 self-start px-2 text-xs"
        onClick={() => setAberto(false)}
      >
        Esconder respostas
      </Button>
    </div>
  );
}

export function ComentarioDaTarefa({ c, euId, nomeDe }: Props) {
  const [editando, setEditando] = useState(false);
  const autor = c.autor?.nome ?? "Alguém da equipe";
  return (
    <article aria-label={`Comentário de ${autor}`} className="flex flex-col gap-1 py-2">
      <p className="flex items-baseline gap-2 text-xs">
        <span className="font-medium text-foreground">{autor}</span>
        <span className="text-muted-foreground tabular-nums">{dataHora(c.criadoEm)}</span>
        {c.editadoEm !== undefined && <span className="text-muted-foreground">(editado)</span>}
      </p>
      {editando ? (
        <EdicaoDoComentario c={c} aoFechar={() => setEditando(false)} />
      ) : (
        <p className="text-sm whitespace-pre-wrap">{c.texto}</p>
      )}
      <Situacao c={c} />
      {c.anexos.map((a) => (
        <LinkDoAnexo key={a.id} a={a} />
      ))}
      <div className="flex flex-wrap items-center gap-1">
        <ReacoesDoComentario c={c} euId={euId} nomeDe={nomeDe} />
        {!editando && (
          <AcoesDoComentario c={c} meu={c.autor?.id === euId} aoEditar={() => setEditando(true)} />
        )}
      </div>
      {c.paiId === undefined && <Respostas c={c} euId={euId} nomeDe={nomeDe} />}
    </article>
  );
}
