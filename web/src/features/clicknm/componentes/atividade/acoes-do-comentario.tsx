import { useState } from "react";

import { Button } from "@/ui/button";

import type { Comentario } from "../../api/atividade";
import { useApagarComentario, useMudarComentario } from "../../api/comentarios";
import { Atribuir } from "./atribuir";
import { falha } from "./formato";

interface Props {
  c: Comentario;
  meu: boolean;
  aoEditar: () => void;
}

function Apagar({ c }: { c: Comentario }) {
  const apagar = useApagarComentario(c.tarefaId);
  const [confirmando, setConfirmando] = useState(false);
  if (!confirmando) {
    return (
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => setConfirmando(true)}>
        Apagar
      </Button>
    );
  }
  return (
    <span className="flex items-center gap-1 text-xs">
      {c.paiId === undefined ? "Apagar o comentário e as respostas?" : "Apagar a resposta?"}
      <Button
        variante="contorno"
        className="h-7 px-2 text-xs text-destructive"
        disabled={apagar.isPending}
        onClick={() => apagar.mutate(c.id)}
      >
        Apagar comentário
      </Button>
      <Button
        variante="fantasma"
        className="h-7 px-2 text-xs"
        onClick={() => setConfirmando(false)}
      >
        Cancelar
      </Button>
      {apagar.isError && (
        <span role="alert" className="text-destructive">
          {falha(apagar.error, "O comentário não foi apagado. Tente de novo.")}
        </span>
      )}
    </span>
  );
}

// atribuir e resolver: quem vê a tarefa; editar e apagar: só o autor
export function AcoesDoComentario({ c, meu, aoEditar }: Props) {
  const mudar = useMudarComentario(c.tarefaId);
  const resolvido = c.resolvidoEm !== undefined;
  return (
    <div className="flex flex-wrap items-center gap-1">
      <Atribuir
        valor={c.atribuidoA?.id ?? ""}
        desligado={mudar.isPending}
        aoMudar={(id) => mudar.mutate({ id: c.id, mudanca: { atribuidoA: id === "" ? null : id } })}
      />
      {c.atribuidoA !== undefined && (
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          disabled={mudar.isPending}
          onClick={() => mudar.mutate({ id: c.id, mudanca: { resolvido: !resolvido } })}
        >
          {resolvido ? "Reabrir comentário" : "Resolver comentário"}
        </Button>
      )}
      {meu && (
        <>
          <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={aoEditar}>
            Editar
          </Button>
          <Apagar c={c} />
        </>
      )}
      {mudar.isError && (
        <p role="alert" className="w-full text-xs text-destructive">
          {falha(mudar.error, "O comentário não foi alterado. Tente de novo.")}
        </p>
      )}
    </div>
  );
}
