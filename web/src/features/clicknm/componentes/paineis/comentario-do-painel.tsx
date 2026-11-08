import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import {
  useApagarComentarioDoPainel,
  useEditarComentarioDoPainel,
  type ComentarioDoPainel,
} from "../../api/comentarios-painel";
import { dataHora, falha } from "../atividade/formato";

interface Props {
  c: ComentarioDoPainel;
  meu: boolean;
}

// sem resposta em thread nem reação: autor, quando, o texto; editar e apagar só para o autor
export function ComentarioNoPainel({ c, meu }: Props) {
  const [editando, setEditando] = useState(false);
  const autor = c.autor?.nome ?? "Alguém da equipe";
  return (
    <li aria-label={`Comentário de ${autor}`} className="flex flex-col gap-1 py-2">
      <p className="flex items-baseline gap-2 text-xs">
        <span className="font-medium text-foreground">{autor}</span>
        <span className="text-muted-foreground tabular-nums">{dataHora(c.criadoEm)}</span>
        {c.editadoEm !== undefined && <span className="text-muted-foreground">(editado)</span>}
      </p>
      {editando ? (
        <Edicao c={c} aoFechar={() => setEditando(false)} />
      ) : (
        <p className="text-[13px] whitespace-pre-wrap">{c.texto}</p>
      )}
      {meu && !editando && <AcoesDoAutor c={c} aoEditar={() => setEditando(true)} />}
    </li>
  );
}

function AcoesDoAutor({ c, aoEditar }: { c: ComentarioDoPainel; aoEditar: () => void }) {
  const apagar = useApagarComentarioDoPainel(c.visualizacaoId);
  const [confirmando, setConfirmando] = useState(false);
  return (
    <div className="flex flex-wrap items-center gap-1 text-xs">
      {confirmando ? (
        <ConfirmarApagar
          pendente={apagar.isPending}
          aoApagar={() => apagar.mutate(c.id)}
          aoCancelar={() => setConfirmando(false)}
        />
      ) : (
        <>
          <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={aoEditar}>
            Editar
          </Button>
          <Button
            variante="fantasma"
            className="h-7 px-2 text-xs"
            onClick={() => setConfirmando(true)}
          >
            Apagar
          </Button>
        </>
      )}
      {apagar.isError && (
        <span role="alert" className="text-destructive">
          {falha(apagar.error, "O comentário não foi apagado. Tente de novo.")}
        </span>
      )}
    </div>
  );
}

function ConfirmarApagar(p: { pendente: boolean; aoApagar: () => void; aoCancelar: () => void }) {
  return (
    <>
      Apagar o comentário?
      <Button
        variante="contorno"
        className="h-7 px-2 text-xs text-destructive"
        disabled={p.pendente}
        onClick={p.aoApagar}
      >
        Apagar comentário
      </Button>
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </>
  );
}

// o PATCH do painel só troca o texto: a menção vale na hora de comentar
function Edicao({ c, aoFechar }: { c: ComentarioDoPainel; aoFechar: () => void }) {
  const [texto, setTexto] = useState(c.texto);
  const editar = useEditarComentarioDoPainel(c.visualizacaoId);
  const salvar = (e: FormEvent) => {
    e.preventDefault();
    const limpo = texto.trim();
    if (limpo !== "") editar.mutate({ id: c.id, texto: limpo }, { onSuccess: aoFechar });
  };
  return (
    <form onSubmit={salvar} className="flex flex-col gap-2">
      <textarea
        aria-label="Editar comentário"
        rows={2}
        maxLength={10000}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
        className="max-h-40 min-h-16 w-full resize-y rounded-md border bg-background px-3 py-2 text-sm"
      />
      <div className="flex gap-2">
        <Button type="submit" className="h-8" disabled={texto.trim() === "" || editar.isPending}>
          Salvar comentário
        </Button>
        <Button variante="fantasma" className="h-8" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
      {editar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {falha(editar.error, "O comentário não foi salvo. Tente de novo.")}
        </p>
      )}
    </form>
  );
}
