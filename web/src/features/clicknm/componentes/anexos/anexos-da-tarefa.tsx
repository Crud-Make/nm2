import { useState } from "react";

import { Button } from "@/ui/button";

import {
  textoDoErroDeAnexo,
  useApagarAnexo,
  useEnviarAnexo,
  type AnexoTarefa,
} from "../../api/anexos";
import { dataHora } from "../atividade/formato";
import { EscolherArquivo } from "./escolher-arquivo";
import { LinkDoAnexo } from "./link-do-anexo";

function Enviar({ tarefaId }: { tarefaId: string }) {
  const enviar = useEnviarAnexo(tarefaId);
  return (
    <div className="flex flex-col items-end gap-1">
      <EscolherArquivo
        rotulo="Enviar arquivo"
        rotuloDoCampo="Arquivo para anexar à tarefa"
        enviando={enviar.isPending}
        aoEscolher={(f) => enviar.mutate(f)}
      />
      {enviar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {textoDoErroDeAnexo(enviar.error, "O arquivo não foi enviado. Tente de novo.")}
        </p>
      )}
    </div>
  );
}

function Apagar({ a }: { a: AnexoTarefa }) {
  const apagar = useApagarAnexo(a.tarefaId);
  const [confirmando, setConfirmando] = useState(false);
  return (
    <div className="flex shrink-0 flex-col items-end gap-1">
      {confirmando ? (
        <span className="flex gap-1">
          <Button
            variante="contorno"
            className="h-7 px-2 text-xs text-destructive"
            disabled={apagar.isPending}
            onClick={() => apagar.mutate(a.id)}
          >
            Apagar arquivo
          </Button>
          <Button
            variante="fantasma"
            className="h-7 px-2 text-xs"
            onClick={() => setConfirmando(false)}
          >
            Cancelar
          </Button>
        </span>
      ) : (
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          onClick={() => setConfirmando(true)}
        >
          Apagar
        </Button>
      )}
      {apagar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {textoDoErroDeAnexo(apagar.error, "O arquivo não foi apagado. Tente de novo.")}
        </p>
      )}
    </div>
  );
}

function Linha({ a }: { a: AnexoTarefa }) {
  return (
    <li className="flex items-start justify-between gap-3 py-2">
      <div className="min-w-0">
        <LinkDoAnexo a={a} />
        <p className="text-xs text-muted-foreground tabular-nums">
          {a.enviadoPor?.nome ?? "Alguém da equipe"} · {dataHora(a.criadoEm)}
        </p>
      </div>
      <Apagar a={a} />
    </li>
  );
}

// anexos da tarefa; a lista vem da ficha (TarefaCompleta.anexos), spec 055, item 16
export function AnexosDaTarefa({ tarefaId, anexos }: { tarefaId: string; anexos: AnexoTarefa[] }) {
  return (
    <section aria-label="Anexos" className="flex flex-col gap-2">
      <div className="flex items-start justify-between gap-2">
        <h3 className="text-sm font-medium">
          Anexos <span className="text-muted-foreground tabular-nums">{anexos.length}</span>
        </h3>
        <Enviar tarefaId={tarefaId} />
      </div>
      {anexos.length === 0 ? (
        <p className="text-sm text-muted-foreground">Nenhum arquivo anexado a esta tarefa.</p>
      ) : (
        <ul aria-label="Arquivos da tarefa" className="flex flex-col divide-y">
          {anexos.map((a) => (
            <Linha key={a.id} a={a} />
          ))}
        </ul>
      )}
    </section>
  );
}
