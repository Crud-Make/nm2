import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useModelos } from "../api/arquivos";
import {
  useEnviarPlanilha,
  type PlanilhaDoLote,
} from "../api/arquivos-do-lote";
import { usePedirLote } from "../api/lotes";
import { detalheDoErro } from "../api/problema";
import { AmostraDaPlanilha } from "./amostra-da-planilha";
import { mensagemDoErroDoLote } from "./erro-do-lote";
import { EscolherArquivo } from "./escolher-arquivo";
import { CampoDoTitulo } from "./passo-modelo";

const PLANILHA =
  ".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";

// um documento por linha da planilha, trocando os {{campos}} do modelo (spec 056, item 27)
function useMalaDireta(aoCriar: (loteId: string) => void) {
  const pedir = usePedirLote();
  const [modeloId, setModeloId] = useState("");
  const [planilha, setPlanilha] = useState<PlanilhaDoLote | null>(null);
  const [titulo, setTitulo] = useState("");
  const [chave] = useState(() => crypto.randomUUID());
  const pode =
    modeloId !== "" &&
    planilha !== null &&
    titulo.trim() !== "" &&
    !pedir.isPending;
  const enviar = () => {
    if (planilha === null) return;
    pedir.mutate(
      {
        tipo: "mala_direta",
        titulo: titulo.trim(),
        modeloId,
        planilhaId: planilha.id,
        chaveIdempotencia: chave,
      },
      { onSuccess: (lote) => aoCriar(lote.id) },
    );
  };
  return {
    pedir,
    pode,
    enviar,
    modeloId,
    setModeloId,
    planilha,
    setPlanilha,
    titulo,
    setTitulo,
  };
}

export function PedirMalaDireta({
  aoCriar,
}: {
  aoCriar: (loteId: string) => void;
}) {
  const p = useMalaDireta(aoCriar);
  return (
    <form
      aria-label="Mala direta"
      className="max-w-3xl space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (p.pode) p.enviar();
      }}
    >
      <p className="text-sm text-muted-foreground">
        Cada linha da planilha vira um documento do modelo, com os campos{" "}
        {"{{coluna}}"} trocados pelos valores da linha.
      </p>
      <ModeloDaMalaDireta valor={p.modeloId} aoMudar={p.setModeloId} />
      <PlanilhaDaMalaDireta planilha={p.planilha} aoMudar={p.setPlanilha} />
      <CampoDoTitulo valor={p.titulo} aoMudar={p.setTitulo} />
      {p.pedir.isError && <ErroDaMalaDireta erro={p.pedir.error} />}
      <Button type="submit" disabled={!p.pode}>
        {p.pedir.isPending ? "Gerando…" : "Gerar os documentos"}
      </Button>
    </form>
  );
}

const CAMPOS_FORA = "campos do modelo fora da planilha";

// o 422 diz quais campos do modelo não são colunas da planilha: nada foi gerado
function ErroDaMalaDireta({ erro }: { erro: unknown }) {
  if (erro instanceof ErroDaApi && erro.titulo === CAMPOS_FORA) {
    return (
      <div role="alert" className="border-l-2 border-destructive pl-3 text-sm">
        <p className="font-medium text-destructive">
          Nenhum documento foi gerado.
        </p>
        <p>{detalheDoErro(erro)}</p>
        <p className="text-muted-foreground">
          Inclua essas colunas na planilha e envie de novo, ou troque o modelo.
        </p>
      </div>
    );
  }
  return (
    <p role="alert" className="text-sm text-destructive">
      {mensagemDoErroDoLote(
        erro,
        "Não foi possível gerar os documentos. Tente de novo.",
        {
          404: "O modelo ou a planilha não foi encontrado. Escolha o modelo e envie a planilha de novo.",
          409: "O modelo ainda está sendo lido. Tente de novo em instantes.",
        },
      )}
    </p>
  );
}

function ModeloDaMalaDireta({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (id: string) => void;
}) {
  const modelos = useModelos();
  const vazio = modelos.isSuccess && modelos.data.length === 0;
  return (
    <div className="space-y-1">
      <Label htmlFor="modelo-da-mala-direta">Modelo de peça</Label>
      <select
        id="modelo-da-mala-direta"
        className="h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm"
        value={valor}
        disabled={!modelos.isSuccess || vazio}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">
          {modelos.isPending
            ? "Lendo os modelos…"
            : modelos.isError
              ? "Não foi possível ler os modelos"
              : "Escolha o modelo"}
        </option>
        {modelos.data?.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
      {vazio && (
        <p className="text-sm text-muted-foreground">
          Nenhum modelo de peça ainda. Suba um .docx em Modelos de peça, na aba
          Minutas.
        </p>
      )}
    </div>
  );
}

interface PropsDaPlanilha {
  planilha: PlanilhaDoLote | null;
  aoMudar: (planilha: PlanilhaDoLote) => void;
}

function PlanilhaDaMalaDireta({ planilha, aoMudar }: PropsDaPlanilha) {
  const enviar = useEnviarPlanilha();
  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">
        Planilha (CSV ou XLSX, até 200 linhas)
      </p>
      <EscolherArquivo
        rotulo={planilha === null ? "Enviar planilha" : "Trocar planilha"}
        aceita={PLANILHA}
        ocupado={enviar.isPending}
        aoEscolher={(arquivo) => enviar.mutate(arquivo, { onSuccess: aoMudar })}
      />
      {enviar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErroDoLote(
            enviar.error,
            "Não foi possível ler a planilha. Confira se é CSV ou XLSX com cabeçalho.",
          )}
        </p>
      )}
      {planilha === null ? (
        <p className="text-sm text-muted-foreground">
          A primeira linha da planilha são os nomes das colunas, iguais aos
          campos do modelo.
        </p>
      ) : (
        <AmostraDaPlanilha planilha={planilha} />
      )}
    </div>
  );
}
