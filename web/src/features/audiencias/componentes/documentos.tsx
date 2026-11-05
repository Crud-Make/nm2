import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  NOME_DO_MODELO_DO_ROL,
  useDocumentosDaAudiencia,
  useGerarRol,
  useModeloDoRol,
} from "../api/documentos";
import { DIA_E_HORA } from "../datas";
import type { AudienciaDetalhe } from "../rotulos";
import { SeloFaseDois } from "./fase-dois";

// spec 033, cenário 27: o rol sai do modelo "Rol de Testemunhas" com cliente, processo, advogado e as
// testemunhas da audiência, preenchidos no servidor; a tarefa de protocolo segue com o módulo Tarefas
export function Documentos({ a }: { a: AudienciaDetalhe }) {
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-2">
        <GerarRol a={a} />
        <Button
          variante="contorno"
          className="h-8 px-3"
          disabled
          title="Depende do módulo Tarefas, ainda não disponível"
        >
          Criar tarefa para protocolo
        </Button>
        <Button
          variante="contorno"
          className="h-8 px-3"
          disabled
          title="Fase 2 — integração com assinatura eletrônica ainda não disponível"
        >
          Enviar para assinatura <SeloFaseDois />
        </Button>
      </div>
      <Lista audienciaId={a.id} />
    </div>
  );
}

function GerarRol({ a }: { a: AudienciaDetalhe }) {
  const modelo = useModeloDoRol();
  const gerar = useGerarRol(a.id);
  // a chave só muda depois de gerar: o clique repetido no meio do envio não duplica o rol
  const [chave, setChave] = useState(() => crypto.randomUUID());
  const semModelo = modelo.data === null;
  const aoGerar = () => {
    if (!modelo.data) return;
    gerar.mutate(
      {
        modeloId: modelo.data.id,
        clienteId: a.cliente.id,
        processoId: a.processoId,
        chave,
      },
      { onSuccess: () => setChave(crypto.randomUUID()) },
    );
  };
  return (
    <>
      <Button
        className="h-8 px-3"
        disabled={!modelo.data || gerar.isPending}
        title={
          semModelo
            ? `Cadastre o modelo "${NOME_DO_MODELO_DO_ROL}" na Produção Jurídica para gerar o rol`
            : undefined
        }
        onClick={aoGerar}
      >
        {gerar.isPending ? "Gerando…" : "Gerar Rol de Testemunhas"}
      </Button>
      <Aviso gerado={gerar.isSuccess} falhou={gerar.isError} modeloFalhou={modelo.isError} />
    </>
  );
}

function Aviso(p: { gerado: boolean; falhou: boolean; modeloFalhou: boolean }) {
  if (p.falhou || p.modeloFalhou) {
    const texto = p.falhou
      ? "Não foi possível gerar o rol. Tente de novo."
      : "Não foi possível conferir o modelo do rol. Recarregue a página.";
    return (
      <p role="alert" className="w-full text-sm text-destructive">
        {texto}
      </p>
    );
  }
  if (!p.gerado) return null;
  return (
    <p role="status" className="w-full text-sm">
      Rol de testemunhas gerado. Revise na Produção Jurídica e complete os campos entre colchetes.
    </p>
  );
}

const STATUS = {
  rascunho: "Rascunho",
  finalizado: "Finalizado",
  protocolada: "Protocolada",
} as const;

function Lista({ audienciaId }: { audienciaId: string }) {
  const documentos = useDocumentosDaAudiencia(audienciaId);
  if (documentos.isPending) {
    return (
      <Carregando rotulo="Carregando documentos">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  }
  if (documentos.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os documentos. Tente de novo."
        aoTentar={() => void documentos.refetch()}
      />
    );
  }
  if (documentos.data.length === 0) {
    return (
      <div className="rounded-lg border border-dashed">
        <EstadoVazio titulo="Nenhum documento vinculado a esta audiência">
          Rol de testemunhas, petições e outros documentos gerados para esta audiência aparecem aqui
          e também na Produção Jurídica.
        </EstadoVazio>
      </div>
    );
  }
  return (
    <ul className="divide-y rounded-lg border">
      {documentos.data.map((d) => (
        <li key={d.id} className="flex items-center justify-between gap-3 px-3 py-2 text-sm">
          <span className="min-w-0 truncate font-medium">{d.nome}</span>
          <span className="shrink-0 text-xs text-muted-foreground">
            {STATUS[d.status]} · {DIA_E_HORA.format(new Date(d.atualizadoEm))}
          </span>
        </li>
      ))}
    </ul>
  );
}
