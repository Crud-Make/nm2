import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import type { Comentario } from "../../api/atividade";
import { useEquipe } from "../../api/arvore";
import { useMudarComentario } from "../../api/comentarios";
import { CampoComMencao } from "./campo-com-mencao";
import { falha } from "./formato";
import { mencionadosNoTexto } from "./mencao";

// só o autor edita; o servidor grava editadoEm
export function EdicaoDoComentario({ c, aoFechar }: { c: Comentario; aoFechar: () => void }) {
  const [texto, setTexto] = useState(c.texto);
  const [ids, setIds] = useState(c.mencionados);
  const mudar = useMudarComentario(c.tarefaId);
  const equipe = useEquipe();
  const salvar = (e: FormEvent) => {
    e.preventDefault();
    const limpo = texto.trim();
    if (limpo === "") return;
    const mencionados = mencionadosNoTexto(limpo, ids, equipe.data ?? []);
    mudar.mutate({ id: c.id, mudanca: { texto: limpo, mencionados } }, { onSuccess: aoFechar });
  };
  return (
    <form onSubmit={salvar} className="flex flex-col gap-2">
      <CampoComMencao
        rotulo="Editar comentário"
        valor={texto}
        aoMudar={setTexto}
        aoMencionar={(id) => setIds((a) => (a.includes(id) ? a : [...a, id]))}
      />
      <div className="flex gap-2">
        <Button type="submit" className="h-8" disabled={texto.trim() === "" || mudar.isPending}>
          Salvar comentário
        </Button>
        <Button variante="fantasma" className="h-8" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
      {mudar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {falha(mudar.error, "O comentário não foi salvo. Tente de novo.")}
        </p>
      )}
    </form>
  );
}
