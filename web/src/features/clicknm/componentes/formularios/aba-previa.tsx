import { useState } from "react";

import { Button } from "@/ui/button";
import { FolhaDoFormulario } from "@/ui/formulario";

import { useEquipe } from "../../api/arvore";
import type { Pergunta } from "../../api/formularios";
import type { Rascunho } from "./modelo";

// na página pública a pergunta de pessoas traz a equipe; na prévia, a equipe carregada aqui
function useComEquipe(perguntas: readonly Pergunta[]) {
  const equipe = useEquipe();
  const pessoasElegiveis = (equipe.data ?? []).map((u) => ({ id: u.id, nome: u.nome }));
  return perguntas.map((p) => (p.tipo === "pessoas" ? { ...p, pessoasElegiveis } : p));
}

// a prévia do rascunho (sem salvar): o botão confere as obrigatórias e mostra o fim, sem criar tarefa
export function AbaPrevia({ rascunho }: { rascunho: Rascunho }) {
  const [rodada, setRodada] = useState(0);
  const [enviado, setEnviado] = useState(false);
  const { config } = rascunho;
  const perguntas = useComEquipe(rascunho.perguntas);
  const recomecar = () => {
    setEnviado(false);
    setRodada((n) => n + 1);
  };
  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-4 rounded-xl border p-5">
      <p className="text-[13px] text-muted-foreground">
        Prévia do que está na tela, mesmo sem salvar. Enviar aqui não cria tarefa.
      </p>
      {enviado ? (
        <div role="status" className="flex flex-col items-center gap-3 py-4 text-center">
          <p className="whitespace-pre-line">
            {config.redirecionarPara === undefined
              ? config.mensagemFinal
              : `Depois do envio a página abre ${config.redirecionarPara}`}
          </p>
          <Button variante="contorno" className="h-8" onClick={recomecar}>
            Recomeçar a prévia
          </Button>
        </div>
      ) : (
        <FolhaDoFormulario
          key={rodada}
          nome={rascunho.nome}
          descricao={rascunho.descricao}
          perguntas={perguntas}
          textoBotao={config.textoBotao}
          corPrimaria={config.tema?.corPrimaria}
          aoEnviar={() => setEnviado(true)}
        />
      )}
    </div>
  );
}
