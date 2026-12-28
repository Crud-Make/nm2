import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useStatusDoNo } from "../api/status";
import type { ConjuntoStatus, DonoTipo, No, Status } from "../api/tipos";
import { ordenarStatus } from "../regras";
import { idDoNo, nomeDoNo } from "./acoes";
import { ErroPerto } from "./erro-perto";
import { GruposDeStatus } from "./grupos-de-status";
import { AplicarModelo, SalvarComoModelo } from "./modelos-de-status";
import { PassoDoMapaDeStatus } from "./passo-do-mapa";
import { useEditorDeStatus } from "./use-editor-de-status";

function paiDe(no: No): { tipo: DonoTipo; id: string } | undefined {
  if (no.tipo === "pasta") return { tipo: "espaco", id: no.pasta.espacoId };
  if (no.tipo === "lista") {
    const { pastaId, espacoId } = no.lista;
    return pastaId === undefined
      ? { tipo: "espaco", id: espacoId }
      : { tipo: "pasta", id: pastaId };
  }
  return undefined;
}

export function EditorDeStatus({ no, aoFechar }: { no: No; aoFechar: () => void }) {
  const pai = paiDe(no);
  const doNo = useStatusDoNo(no.tipo, idDoNo(no));
  const doPai = useStatusDoNo(pai?.tipo ?? "espaco", pai?.id);
  if (doNo.isPending || (pai !== undefined && doPai.isPending)) {
    return (
      <Carregando rotulo="Carregando status">
        <Esqueleto className="h-64 max-w-xl" />
      </Carregando>
    );
  }
  if (doNo.isLoadingError || doPai.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os status."
        aoTentar={() => void Promise.all([doNo.refetch(), doPai.refetch()])}
      />
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={doNo.isRefetchError ? doNo : doPai} />
      <Formulario
        no={no}
        conjunto={doNo.data}
        doPai={doPai.data?.itens ?? []}
        temPai={pai !== undefined}
        aoFechar={aoFechar}
      />
    </>
  );
}

interface FormularioProps {
  no: No;
  conjunto: ConjuntoStatus;
  doPai: readonly Status[];
  temPai: boolean;
  aoFechar: () => void;
}

function Formulario(p: FormularioProps) {
  const donoId = idDoNo(p.no);
  const ed = useEditorDeStatus({
    donoTipo: p.no.tipo,
    donoId,
    conjunto: p.conjunto,
    doPai: p.doPai,
    aoGravar: p.aoFechar,
  });
  return (
    <section aria-label={`Status de ${nomeDoNo(p.no)}`} className="flex max-w-xl flex-col gap-4">
      <h1 className="text-[15px] font-semibold">Status de {nomeDoNo(p.no)}</h1>
      {p.temPai && <Origem proprios={ed.proprios} aoMudar={ed.mudarModo} />}
      {ed.proprios ? (
        <>
          <AplicarModelo aoAplicar={ed.aplicarModelo} />
          <GruposDeStatus rascunho={ed.rascunho} aoMudar={ed.setRascunho} />
        </>
      ) : (
        <p className="text-[13px] text-texto-2">Vale o que o pai usa: {nomesDe(p.doPai)}.</p>
      )}
      {ed.mapa !== null && (
        <PassoDoMapaDeStatus
          saem={ed.saem}
          destinos={ed.destinos}
          mapa={ed.mapa}
          aoEscolher={ed.escolher}
        />
      )}
      <ErroPerto texto={ed.erro} />
      <Rodape
        bloqueado={ed.pendente || ed.semMudanca}
        pedeMapa={ed.mapa === null && ed.saem.length > 0}
        aoGravar={ed.gravar}
        aoCancelar={p.aoFechar}
      />
      {!p.conjunto.herdado && <SalvarComoModelo donoTipo={p.no.tipo} donoId={donoId} />}
    </section>
  );
}

function nomesDe(status: readonly Status[]) {
  return ordenarStatus(status)
    .map((s) => s.nome)
    .join(", ");
}

function Origem({
  proprios,
  aoMudar,
}: {
  proprios: boolean;
  aoMudar: (proprios: boolean) => void;
}) {
  return (
    <div role="radiogroup" aria-label="Origem dos status" className="flex gap-4 text-[13px]">
      <label className="flex items-center gap-2">
        <input type="radio" checked={!proprios} onChange={() => aoMudar(false)} />
        Herdar do pai
      </label>
      <label className="flex items-center gap-2">
        <input type="radio" checked={proprios} onChange={() => aoMudar(true)} />
        Usar status próprios
      </label>
    </div>
  );
}

interface RodapeProps {
  bloqueado: boolean;
  pedeMapa: boolean;
  aoGravar: () => void;
  aoCancelar: () => void;
}

function Rodape({ bloqueado, pedeMapa, aoGravar, aoCancelar }: RodapeProps) {
  return (
    <div className="flex gap-2">
      <Button disabled={bloqueado} onClick={aoGravar}>
        {pedeMapa ? "Escolher destino das tarefas" : "Gravar status"}
      </Button>
      <Button variante="contorno" onClick={aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
