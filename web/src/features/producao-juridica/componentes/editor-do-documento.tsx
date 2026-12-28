import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useDocumento } from "../api/documentos";
import type { DocumentoProducao, StatusDocumentoProducao } from "../api/tipos";
import { ExcluirDocumento } from "./excluir-documento";
import { ExportarDocumento } from "./exportar-documento";
import { FontesOficiais } from "./fontes-oficiais";
import { Janela } from "./janela";
import { ComAjusteDoCaco } from "./pedir-ajuste";
import { ReescreverTrecho, type Selecao } from "./reescrever-trecho";
import { AvisoDeFaltando, AvisoDeIncompleto, Retorno } from "./retorno-do-editor";
import { SeloDoStatus } from "./selo-do-status";
import {
  useFecharSalvando,
  useSalvamentoAutomatico,
  type Salvamento,
} from "./use-salvamento-automatico";

interface Props {
  id: string;
  // só na criação: quantos [campos] ficaram sem dado
  faltando?: number;
  // só logo depois da redação pelo Caco: os sites oficiais lidos (spec 093)
  fontes?: DocumentoProducao["fontes"];
  aoFechar: () => void;
}

export function EditorDoDocumento({ id, faltando, fontes, aoFechar }: Props) {
  const consulta = useDocumento(id);
  // recarregar (depois de um 409) recria o formulário com a versão nova
  const [recarga, setRecarga] = useState(0);
  if (consulta.isPending || consulta.isLoadingError) {
    return (
      <Janela titulo="Documento" aoFechar={aoFechar} larga>
        {consulta.isPending ? (
          <Carregando rotulo="Abrindo o documento">
            <Esqueleto className="h-80 w-full" />
          </Carregando>
        ) : (
          <EstadoErro
            mensagem="Não foi possível abrir o documento."
            aoTentar={() => void consulta.refetch()}
          />
        )}
      </Janela>
    );
  }
  return (
    <Formulario
      key={recarga}
      documento={consulta.data}
      aviso={<AvisoDeFalha consulta={consulta} />}
      faltando={faltando}
      fontes={fontes}
      // sem a versão nova na mão, recriar o formulário só jogaria fora o texto da tela
      aoRecarregar={() =>
        void consulta.refetch().then((r) => r.isSuccess && setRecarga((n) => n + 1))
      }
      aoFechar={aoFechar}
    />
  );
}

function Vinculos({ documento: d }: { documento: DocumentoProducao }) {
  return (
    <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
      <SeloDoStatus status={d.status} />
      {d.cliente && (
        <span>
          Cliente: <strong>{d.cliente.nome}</strong>
        </span>
      )}
      {d.processo && (
        <span>
          Processo: <span className="font-mono tabular-nums">{d.processo.numero}</span>
        </span>
      )}
    </div>
  );
}

interface FormProps {
  documento: DocumentoProducao;
  aviso: ReactNode;
  faltando?: number;
  fontes?: DocumentoProducao["fontes"];
  aoRecarregar: () => void;
  aoFechar: () => void;
}

function Formulario({ documento: d, aviso, faltando, fontes, aoRecarregar, aoFechar }: FormProps) {
  const e = useSalvamentoAutomatico(d);
  const { fechar, barrada } = useFecharSalvando(e, aoFechar);
  const titulo = d.tipoDocumento ?? (d.tipo === "peticao" ? "Petição" : "Documento");
  return (
    <Janela titulo={titulo} aoFechar={fechar} larga>
      <div className="space-y-3 print:hidden">
        {aviso}
        <Vinculos documento={{ ...d, status: e.status }} />
        <AvisoDeFaltando faltando={faltando} />
        <AvisoDeIncompleto conteudo={e.conteudo} />
        <FontesOficiais fontes={fontes} />
        <Input
          aria-label="Nome do documento"
          name="nome"
          value={e.nome}
          onChange={(ev) => e.setNome(ev.target.value)}
          className="font-medium"
        />
        <ComAjusteDoCaco id={d.id} salvamento={e}>
          <Texto id={d.id} salvamento={e} />
        </ComAjusteDoCaco>
      </div>
      <Retorno
        salvamento={e}
        aoRecarregar={aoRecarregar}
        aoFecharSemSalvar={barrada ? aoFechar : undefined}
      />
      <Acoes documento={d} salvamento={e} aoFechar={aoFechar} />
    </Janela>
  );
}

// o trecho marcado no texto é o que o Caco reescreve
function Texto({ id, salvamento: e }: { id: string; salvamento: Salvamento }) {
  const [selecao, setSelecao] = useState<Selecao | null>(null);
  const [reescrevendo, setReescrevendo] = useState<Selecao | null>(null);
  const marcar = (t: HTMLTextAreaElement) =>
    setSelecao(
      t.selectionEnd > t.selectionStart ? { inicio: t.selectionStart, fim: t.selectionEnd } : null,
    );
  return (
    <>
      <textarea
        aria-label="Conteúdo do documento"
        name="conteudo"
        value={e.conteudo}
        onChange={(ev) => e.setConteudo(ev.target.value)}
        onSelect={(ev) => marcar(ev.currentTarget)}
        className="min-h-[420px] w-full rounded-lg border border-input bg-card p-3 font-mono text-xs"
      />
      {reescrevendo ? (
        <ReescreverTrecho
          id={id}
          conteudo={e.conteudo}
          selecao={reescrevendo}
          aoTrocar={e.setConteudo}
          aoFechar={() => setReescrevendo(null)}
        />
      ) : (
        <Button
          variante="contorno"
          className="h-8"
          disabled={selecao === null}
          onClick={() => setReescrevendo(selecao)}
        >
          Reescrever com o Caco
        </Button>
      )}
    </>
  );
}

interface AcoesProps {
  documento: DocumentoProducao;
  salvamento: Salvamento;
  aoFechar: () => void;
}

function Acoes({ documento: d, salvamento: e, aoFechar }: AcoesProps) {
  const finalizado = e.status === "finalizado";
  const salvando = e.salvar.isPending;
  const gravar = (status: StatusDocumentoProducao) => void e.gravar(status).catch(() => undefined);
  return (
    <div className="flex flex-wrap justify-between gap-2 pt-4 print:hidden">
      <ExcluirDocumento id={d.id} aoExcluir={aoFechar} />
      <div className="flex flex-wrap gap-2">
        <ExportarDocumento
          id={d.id}
          nome={e.nome}
          antes={() => (e.pendente ? e.gravar() : Promise.resolve())}
        />
        <Button
          variante="contorno"
          className="h-8"
          disabled={salvando}
          onClick={() => gravar(finalizado ? "rascunho" : "finalizado")}
        >
          {finalizado ? "Voltar para rascunho" : "Marcar como finalizado"}
        </Button>
        {finalizado && (
          <Button
            variante="contorno"
            className="h-8"
            disabled={salvando}
            onClick={() => gravar("protocolada")}
          >
            Marcar como protocolada
          </Button>
        )}
        <Button className="h-8" disabled={salvando} onClick={() => gravar(e.status)}>
          Salvar
        </Button>
      </div>
    </div>
  );
}
