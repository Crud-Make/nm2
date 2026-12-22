import { useState } from "react";

import { Button } from "@/ui/button";

import { useAlterarInforme, useEncerrarInforme, type Informe } from "../../api/informes";
import { diaEHora } from "../../formatacao";
import { EditorDeInforme } from "./editor";
import { erroDoEnvio, Etiqueta } from "./prioridade";

const ACAO = "h-7 px-2.5 text-xs";

function quando(iso: string): string {
  return diaEHora(iso).replace(",", "");
}

function Encerrar({ id, aoVoltar }: { id: string; aoVoltar: () => void }) {
  const encerrar = useEncerrarInforme();
  return (
    <div className="flex flex-wrap items-center justify-end gap-2 text-sm">
      <span className="font-medium text-foreground">
        {encerrar.isError ? "Não foi possível encerrar." : "Encerrar este informe?"}
      </span>
      <Button className={ACAO} disabled={encerrar.isPending} onClick={() => encerrar.mutate(id)}>
        Sim
      </Button>
      <Button variante="contorno" className={ACAO} onClick={aoVoltar}>
        Não
      </Button>
    </div>
  );
}

function Rodape(p: { informe: Informe; admin: boolean; aoAlterar: () => void }) {
  const [confirmando, setConfirmando] = useState(false);
  const autor = p.informe.autorNome.trim() === "" ? "Equipe" : p.informe.autorNome;
  if (confirmando) {
    return (
      <footer className="quadro-nota-rodape">
        <Encerrar id={p.informe.id} aoVoltar={() => setConfirmando(false)} />
      </footer>
    );
  }
  return (
    <footer className="quadro-nota-rodape">
      <span className="truncate text-xs text-muted-foreground tabular-nums">
        <span className="font-semibold text-texto-2">{autor}</span> · {quando(p.informe.criadoEm)}
      </span>
      {p.admin ? (
        <span className="flex shrink-0 gap-1">
          <Button variante="fantasma" className={ACAO} onClick={p.aoAlterar}>
            Alterar
          </Button>
          <Button variante="fantasma" className={ACAO} onClick={() => setConfirmando(true)}>
            Encerrar
          </Button>
        </span>
      ) : null}
    </footer>
  );
}

function Alterar({ informe, aoFechar }: { informe: Informe; aoFechar: () => void }) {
  const alterar = useAlterarInforme();
  return (
    <EditorDeInforme
      id={`informe-${informe.id}`}
      inicial={{ texto: informe.texto, prioridade: informe.prioridade }}
      rotulo="Salvar alteração"
      rotuloEnviando="Salvando"
      enviando={alterar.isPending}
      erro={alterar.isError ? erroDoEnvio(alterar.error) : null}
      aoEnviar={(r) => alterar.mutate({ id: informe.id, ...r }, { onSuccess: aoFechar })}
      aoCancelar={aoFechar}
    />
  );
}

// nota fixada no quadro: etiqueta, texto grande, autor e data; o admin altera e encerra ali mesmo
export function Nota({ informe, admin }: { informe: Informe; admin: boolean }) {
  const [alterando, setAlterando] = useState(false);
  return (
    <li className="quadro-nota" data-prioridade={informe.prioridade}>
      {alterando ? (
        <Alterar informe={informe} aoFechar={() => setAlterando(false)} />
      ) : (
        <>
          <Etiqueta prioridade={informe.prioridade} />
          <p className="quadro-nota-texto">{informe.texto}</p>
          <Rodape informe={informe} admin={admin} aoAlterar={() => setAlterando(true)} />
        </>
      )}
    </li>
  );
}
