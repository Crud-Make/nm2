import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { ehStatus, ErroDaApi } from "@/api/erro";

import { useGerarDocumento } from "../api/documentos";
import { useClientesParaEscolher, useProcessosParaEscolher } from "../api/selecao";
import type { DocumentoProducao, ModeloProducao } from "../api/tipos";
import { AvisoDeQualificacao } from "./aviso-de-qualificacao";
import { CAMPO } from "./constantes";
import { Janela } from "./janela";

interface Props {
  modelo: ModeloProducao;
  aoFechar: () => void;
  aoCriar: (documento: DocumentoProducao) => void;
  // peça a partir de uma movimentação: cliente e processo já vêm escolhidos
  clienteInicial?: string;
  processoInicial?: string;
  movimentacaoId?: string;
  // 404 da movimentação: a faixa some e fica o aviso da API
  aoOrigemInvalida?: () => void;
}

// o preenchimento dos {{marcadores}} é do servidor; aqui só se escolhe cliente e processo
export function UsarModelo({ modelo, aoFechar, aoCriar, aoOrigemInvalida, ...origem }: Props) {
  const [clienteId, setClienteId] = useState(origem.clienteInicial ?? "");
  const [processoId, setProcessoId] = useState(origem.processoInicial ?? "");
  const [preencher, setPreencher] = useState(true);
  const { gerar, criar } = useCriar(modelo.id, { aoCriar, aoOrigemInvalida, ...origem });
  const aoCriarDocumento = () =>
    criar({ clienteId: clienteId || undefined, processoId: processoId || undefined, preencher });
  return (
    <Janela titulo={`Usar modelo — ${modelo.nome}`} aoFechar={aoFechar} larga>
      <div className="grid gap-4 sm:grid-cols-2">
        <EscolhaDoCliente valor={clienteId} aoMudar={setClienteId} />
        <EscolhaDoProcesso valor={processoId} aoMudar={setProcessoId} />
      </div>
      <AvisoDeQualificacao clienteId={clienteId} preencher={preencher} aoMudar={setPreencher} />
      <Previa conteudo={modelo.conteudo} erro={gerar.error} />
      <div className="flex justify-end gap-2 pt-4">
        <Button variante="contorno" onClick={aoFechar}>
          Cancelar
        </Button>
        <Button onClick={aoCriarDocumento} disabled={gerar.isPending}>
          Criar documento
        </Button>
      </div>
    </Janela>
  );
}

function Previa({ conteudo, erro }: { conteudo: string; erro: Error | null }) {
  return (
    <>
      <div className="mt-4 space-y-1.5">
        <p className="text-xs text-muted-foreground">
          Conteúdo do modelo — os campos sem dado viram [campo] para revisar no documento
        </p>
        <div className="max-h-[320px] overflow-y-auto rounded-md border bg-muted/30 p-3 font-mono text-xs whitespace-pre-wrap">
          {conteudo}
        </div>
      </div>
      {erro && (
        <p role="alert" className="mt-3 text-sm text-destructive">
          {erro instanceof ErroDaApi && erro.status === 404 && erro.titulo
            ? `${erro.titulo}.`
            : "Não foi possível criar o documento. Confira o cliente e o processo e tente de novo."}
        </p>
      )}
    </>
  );
}

interface Escolha {
  valor: string;
  aoMudar: (id: string) => void;
  id?: string;
}

// o cartão do Caco usa as mesmas escolhas, com id próprio
export function EscolhaDoCliente({ valor, aoMudar, id = "usar-cliente" }: Escolha) {
  const [busca, setBusca] = useState("");
  const consulta = useClientesParaEscolher(busca);
  const opcoes = (consulta.data ?? []).map((c) => ({ id: c.id, rotulo: c.nome }));
  return (
    <Escolher
      id={id}
      rotulo="Cliente (opcional — preenche os dados automaticamente)"
      busca={busca}
      aoBuscar={setBusca}
      valor={valor}
      aoMudar={aoMudar}
      opcoes={opcoes}
      situacao={consulta.isPending ? "lendo" : consulta.isError ? "erro" : "pronto"}
      vazio="Sem cliente"
    />
  );
}

export function EscolhaDoProcesso({ valor, aoMudar, id = "usar-processo" }: Escolha) {
  const [busca, setBusca] = useState("");
  const consulta = useProcessosParaEscolher(busca);
  const opcoes = (consulta.data ?? []).map((p) => ({
    id: p.id,
    rotulo: [p.numeroCnj, p.cliente?.nome].filter(Boolean).join(" · "),
  }));
  return (
    <Escolher
      id={id}
      rotulo="Processo vinculado (opcional)"
      busca={busca}
      aoBuscar={setBusca}
      valor={valor}
      aoMudar={aoMudar}
      opcoes={opcoes}
      situacao={consulta.isPending ? "lendo" : consulta.isError ? "erro" : "pronto"}
      vazio="Sem processo"
    />
  );
}

interface EscolherProps extends Escolha {
  id: string;
  rotulo: string;
  busca: string;
  aoBuscar: (b: string) => void;
  opcoes: { id: string; rotulo: string }[];
  situacao: "lendo" | "erro" | "pronto";
  vazio: string;
}

function Escolher(p: EscolherProps) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      <Input
        aria-label={`Buscar — ${p.rotulo}`}
        value={p.busca}
        onChange={(e) => {
          p.aoBuscar(e.target.value);
          p.aoMudar("");
        }}
        placeholder="Buscar..."
        className="h-9"
      />
      <select
        id={p.id}
        name={p.id}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
        disabled={p.situacao !== "pronto"}
        className={CAMPO}
      >
        <option value="">
          {p.situacao === "lendo"
            ? "Lendo…"
            : p.situacao === "erro"
              ? "Não foi possível ler a lista"
              : p.vazio}
        </option>
        {p.opcoes.map((o) => (
          <option key={o.id} value={o.id}>
            {o.rotulo}
          </option>
        ))}
      </select>
    </div>
  );
}

type Origem = Pick<Props, "aoCriar" | "aoOrigemInvalida" | "movimentacaoId">;

function useCriar(modeloId: string, { aoCriar, aoOrigemInvalida, movimentacaoId }: Origem) {
  // uma chave por abertura: clicar de novo devolve o mesmo documento
  const [chave] = useState(() => crypto.randomUUID());
  const gerar = useGerarDocumento();
  const criar = (e: { clienteId?: string; processoId?: string; preencher: boolean }) =>
    gerar.mutate(
      {
        chave,
        modeloId,
        clienteId: e.clienteId,
        processoId: e.processoId,
        movimentacaoId,
        preencherQualificacao: e.preencher,
      },
      {
        onSuccess: aoCriar,
        onError: (erro) => {
          if (movimentacaoId !== undefined && ehStatus(erro, 404)) aoOrigemInvalida?.();
        },
      },
    );
  return { gerar, criar };
}
