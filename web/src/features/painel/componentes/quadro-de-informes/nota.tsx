import { useState } from "react";

import { Button } from "@/ui/button";

import { useAlterarInforme, useEncerrarInforme, type Informe } from "../../api/informes";
import { diaEHora } from "../../formatacao";
import { EditorDeInforme } from "./editor";
import { erroDoEnvio, Etiqueta } from "./prioridade";

const ACAO = "h-6 px-2 text-[11px]";

function quando(iso: string): string {
  return diaEHora(iso).replace(",", "");
}

function Encerrar({ id, aoVoltar }: { id: string; aoVoltar: () => void }) {
  const encerrar = useEncerrarInforme();
  return (
    <div className="flex flex-wrap items-center justify-end gap-1.5 border-t border-dashed pt-1 text-xs">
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

// autor e data no canto; para o admin, Alterar e Encerrar aparecem no lugar deles ao passar o mouse (ou no foco)
function Topo(p: { informe: Informe; admin: boolean; aoAlterar: () => void; aoEncerrar: () => void }) {
  const autor = p.informe.autorNome.trim() === "" ? "Equipe" : p.informe.autorNome;
  return (
    <div className="quadro-nota-topo">
      <Etiqueta prioridade={p.informe.prioridade} />
      <span className="quadro-nota-meta truncate text-[11px] text-muted-foreground tabular-nums">
        <span className="font-semibold text-texto-2">{autor}</span> · {quando(p.informe.criadoEm)}
      </span>
      {p.admin ? (
        <span className="quadro-nota-acoes">
          <Button variante="fantasma" className={ACAO} onClick={p.aoAlterar}>
            Alterar
          </Button>
          <Button variante="fantasma" className={ACAO} onClick={p.aoEncerrar}>
            Encerrar
          </Button>
        </span>
      ) : null}
    </div>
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

// nota fixada no quadro: etiqueta, autor e data no topo, o texto embaixo; o admin altera e encerra ali mesmo
export function Nota({ informe, admin }: { informe: Informe; admin: boolean }) {
  const [modo, setModo] = useState<"ver" | "alterar" | "encerrar">("ver");
  if (modo === "alterar") {
    return (
      <li className="quadro-nota" data-prioridade={informe.prioridade}>
        <Alterar informe={informe} aoFechar={() => setModo("ver")} />
      </li>
    );
  }
  return (
    <li className="quadro-nota" data-prioridade={informe.prioridade}>
      <Topo
        informe={informe}
        admin={admin}
        aoAlterar={() => setModo("alterar")}
        aoEncerrar={() => setModo("encerrar")}
      />
      <p className="quadro-nota-texto" title={informe.texto}>
        {informe.texto}
      </p>
      {modo === "encerrar" ? <Encerrar id={informe.id} aoVoltar={() => setModo("ver")} /> : null}
    </li>
  );
}
