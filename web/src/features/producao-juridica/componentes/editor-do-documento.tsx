import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useApagarDocumento, useDocumento, useSalvarDocumento } from "../api/documentos";
import type { DocumentoProducao, StatusDocumentoProducao } from "../api/tipos";
import { SeloDoStatus } from "./documentos-recentes";
import { Janela } from "./janela";

interface Props {
  id: string;
  // só na criação: quantos [campos] ficaram sem dado
  faltando?: number;
  aoFechar: () => void;
}

export function EditorDoDocumento({ id, faltando, aoFechar }: Props) {
  const consulta = useDocumento(id);
  // fica fora do formulário: o aviso de salvo ou de conflito sobrevive à troca de versão
  const salvar = useSalvarDocumento();
  if (consulta.isPending || consulta.isError) {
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
  // a chave pela versão recria o formulário quando o documento é recarregado
  return (
    <Formulario
      key={consulta.data.versao}
      documento={consulta.data}
      faltando={faltando}
      salvar={salvar}
      aoRecarregar={() => {
        salvar.reset();
        void consulta.refetch();
      }}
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

type Salvar = ReturnType<typeof useSalvarDocumento>;

interface FormProps {
  documento: DocumentoProducao;
  salvar: Salvar;
  faltando?: number;
  aoRecarregar: () => void;
  aoFechar: () => void;
}

function Formulario({ documento: d, faltando, salvar, aoRecarregar, aoFechar }: FormProps) {
  const [nome, setNome] = useState(d.nome);
  const [conteudo, setConteudo] = useState(d.conteudo);
  const gravar = (status: StatusDocumentoProducao) =>
    salvar.mutate({ id: d.id, nome: nome.trim() || d.nome, conteudo, status, versao: d.versao });
  const titulo = d.tipo === "peticao" ? "Petição" : "Documento";
  return (
    <Janela titulo={titulo} aoFechar={aoFechar} larga>
      <div className="space-y-3 print:hidden">
        <Vinculos documento={d} />
        {faltando !== undefined && faltando > 0 && (
          <p role="status" className="rounded-md bg-atencao-fundo px-3 py-2 text-xs">
            {faltando === 1 ? "1 campo ficou" : `${faltando} campos ficaram`} sem dado, entre
            colchetes. Revise e complete antes de finalizar.
          </p>
        )}
        <Input
          aria-label="Nome do documento"
          name="nome"
          value={nome}
          onChange={(e) => setNome(e.target.value)}
          className="font-medium"
        />
        <textarea
          aria-label="Conteúdo do documento"
          name="conteudo"
          value={conteudo}
          onChange={(e) => setConteudo(e.target.value)}
          className="min-h-[420px] w-full rounded-lg border border-input bg-card p-3 font-mono text-xs"
        />
      </div>
      <div className="hidden text-sm whitespace-pre-wrap print:block">
        <h2 className="mb-4 text-base font-bold">{nome}</h2>
        {conteudo}
      </div>
      <Retorno salvar={salvar} aoRecarregar={aoRecarregar} />
      <Acoes documento={d} salvando={salvar.isPending} gravar={gravar} aoFechar={aoFechar} />
    </Janela>
  );
}

function Retorno({ salvar, aoRecarregar }: { salvar: Salvar; aoRecarregar: () => void }) {
  if (salvar.isError && ehStatus(salvar.error, 409)) {
    return (
      <div
        role="alert"
        className="mt-3 flex flex-wrap items-center gap-3 text-sm text-destructive print:hidden"
      >
        O documento mudou, recarregue.
        <Button variante="contorno" className="h-8" onClick={aoRecarregar}>
          Recarregar documento
        </Button>
      </div>
    );
  }
  if (salvar.isError) {
    return (
      <p role="alert" className="mt-3 text-sm text-destructive print:hidden">
        Não foi possível salvar. Confira o nome e tente de novo.
      </p>
    );
  }
  if (salvar.isSuccess) {
    return (
      <p role="status" className="mt-3 text-sm text-muted-foreground print:hidden">
        Documento salvo.
      </p>
    );
  }
  return null;
}

interface AcoesProps {
  documento: DocumentoProducao;
  salvando: boolean;
  gravar: (status: StatusDocumentoProducao) => void;
  aoFechar: () => void;
}

function Acoes({ documento: d, salvando, gravar, aoFechar }: AcoesProps) {
  const finalizado = d.status === "finalizado";
  return (
    <div className="flex flex-wrap justify-between gap-2 pt-4 print:hidden">
      <Excluir id={d.id} aoExcluir={aoFechar} />
      <div className="flex flex-wrap gap-2">
        <Button variante="contorno" className="h-8" onClick={() => window.print()}>
          Gerar PDF / Imprimir
        </Button>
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
        <Button className="h-8" disabled={salvando} onClick={() => gravar(d.status)}>
          Salvar
        </Button>
      </div>
    </div>
  );
}

function Excluir({ id, aoExcluir }: { id: string; aoExcluir: () => void }) {
  const apagar = useApagarDocumento();
  const [confirmando, setConfirmando] = useState(false);
  if (!confirmando) {
    return (
      <Button
        variante="fantasma"
        className="h-8 text-destructive"
        onClick={() => setConfirmando(true)}
      >
        Excluir
      </Button>
    );
  }
  return (
    <span className="flex flex-wrap items-center gap-2 text-sm">
      Excluir este documento?
      <Button
        className="h-8 bg-destructive hover:bg-destructive/90"
        disabled={apagar.isPending}
        onClick={() => apagar.mutate(id, { onSuccess: aoExcluir })}
      >
        Confirmar exclusão
      </Button>
      <Button variante="fantasma" className="h-8" onClick={() => setConfirmando(false)}>
        Manter
      </Button>
      {apagar.isError && (
        <span role="alert" className="text-destructive">
          Não foi possível excluir. Tente de novo.
        </span>
      )}
    </span>
  );
}
