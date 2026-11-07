import { useState } from "react";

import { Button } from "@/ui/button";
import { FolhaDoFormulario } from "@/ui/formulario";

import type { Rascunho } from "./modelo";

// a prévia do rascunho (sem salvar): o botão confere as obrigatórias e mostra o fim, sem criar tarefa
export function AbaPrevia({ rascunho }: { rascunho: Rascunho }) {
  const [rodada, setRodada] = useState(0);
  const [enviado, setEnviado] = useState(false);
  const { config } = rascunho;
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
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => {
              setEnviado(false);
              setRodada((n) => n + 1);
            }}
          >
            Recomeçar a prévia
          </Button>
        </div>
      ) : (
        <FolhaDoFormulario
          key={rodada}
          nome={rascunho.nome}
          descricao={rascunho.descricao}
          perguntas={rascunho.perguntas}
          textoBotao={config.textoBotao}
          aoEnviar={() => setEnviado(true)}
        />
      )}
    </div>
  );
}
