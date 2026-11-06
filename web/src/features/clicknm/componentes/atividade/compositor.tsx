import { useRef, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import type { AnexoTarefa } from "../../api/anexos";
import { useEquipe } from "../../api/arvore";
import { useComentar } from "../../api/comentarios";
import { AnexosDoRascunho } from "./anexos-do-rascunho";
import { Atribuir } from "./atribuir";
import { CampoComMencao } from "./campo-com-mencao";
import { falha } from "./formato";
import { mencionadosNoTexto } from "./mencao";

function useCampos() {
  const [texto, setTexto] = useState("");
  const [ids, setIds] = useState<string[]>([]);
  const [atribuidoA, setAtribuidoA] = useState("");
  const [anexos, setAnexos] = useState<AnexoTarefa[]>([]);
  const mencionar = (id: string) => setIds((a) => (a.includes(id) ? a : [...a, id]));
  const limpar = () => {
    setTexto("");
    setIds([]);
    setAtribuidoA("");
    setAnexos([]);
  };
  return { texto, setTexto, ids, mencionar, atribuidoA, setAtribuidoA, anexos, setAnexos, limpar };
}

// o mesmo rascunho reenviado depois de falha leva a mesma chave: o servidor não duplica
function useRascunho(tarefaId: string, paiId: string | undefined) {
  const campos = useCampos();
  const chave = useRef(crypto.randomUUID());
  const comentar = useComentar(tarefaId);
  const equipe = useEquipe();
  function enviar() {
    const limpo = campos.texto.trim();
    if (limpo === "" || comentar.isPending) return;
    const corpo = {
      texto: limpo,
      paiId,
      mencionados: mencionadosNoTexto(limpo, campos.ids, equipe.data ?? []),
      atribuidoA: campos.atribuidoA === "" ? undefined : campos.atribuidoA,
      anexoIds: campos.anexos.map((a) => a.id),
    };
    const ok = () => {
      chave.current = crypto.randomUUID();
      campos.limpar();
    };
    comentar.mutate({ corpo, chave: chave.current }, { onSuccess: ok });
  }
  return { ...campos, enviar, comentar };
}

export function Compositor({ tarefaId, paiId }: { tarefaId: string; paiId?: string }) {
  const r = useRascunho(tarefaId, paiId);
  const submeter = (e: FormEvent) => {
    e.preventDefault();
    r.enviar();
  };
  return (
    <form onSubmit={submeter} className="flex flex-col gap-2">
      <CampoComMencao
        rotulo={paiId === undefined ? "Comentário" : "Resposta"}
        valor={r.texto}
        aoMudar={r.setTexto}
        aoMencionar={r.mencionar}
        placeholder="Escreva um comentário; @ menciona alguém da equipe"
      />
      <AnexosDoRascunho tarefaId={tarefaId} anexos={r.anexos} aoMudar={r.setAnexos} />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Atribuir valor={r.atribuidoA} aoMudar={r.setAtribuidoA} />
        <Button
          type="submit"
          className="h-8"
          disabled={r.texto.trim() === "" || r.comentar.isPending}
        >
          {r.comentar.isPending
            ? "Enviando…"
            : paiId === undefined
              ? "Comentar"
              : "Responder comentário"}
        </Button>
      </div>
      {r.comentar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {falha(r.comentar.error, "O comentário não foi enviado. Tente de novo.")}
        </p>
      )}
    </form>
  );
}
