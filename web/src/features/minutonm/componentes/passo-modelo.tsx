import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useModelos } from "../api/arquivos";
import { mensagemDoPedido } from "../formatacao";
import { EscolhaDaGeracao, type OpcoesDaGeracao } from "./opcoes-da-geracao";

export interface CamposDoPedido {
  titulo: string;
  instrucao: string;
  modeloId: string;
  opcoes: OpcoesDaGeracao;
}

interface Props {
  campos: CamposDoPedido;
  aoMudar: (campos: CamposDoPedido) => void;
  pedindo: boolean;
  erro: unknown;
  aoVoltar: () => void;
  aoGerar: () => void;
}

export function PassoModelo({ campos, aoMudar, pedindo, erro, aoVoltar, aoGerar }: Props) {
  const pode = campos.titulo.trim() !== "" && !pedindo;
  return (
    <form
      className="space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (pode) aoGerar();
      }}
    >
      <EscolhaDoModelo
        valor={campos.modeloId}
        aoMudar={(modeloId) => aoMudar({ ...campos, modeloId })}
      />
      <CampoDoTitulo valor={campos.titulo} aoMudar={(titulo) => aoMudar({ ...campos, titulo })} />
      <CampoDeInstrucao
        valor={campos.instrucao}
        aoMudar={(instrucao) => aoMudar({ ...campos, instrucao })}
      />
      <EscolhaDaGeracao
        valor={campos.opcoes}
        aoMudar={(opcoes) => aoMudar({ ...campos, opcoes })}
      />
      {erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoPedido(erro)}
        </p>
      )}
      <div className="flex gap-2">
        <Button variante="contorno" onClick={aoVoltar}>
          Voltar ao contexto
        </Button>
        <Button type="submit" disabled={!pode}>
          {pedindo ? "Pedindo…" : "Gerar minuta"}
        </Button>
      </div>
    </form>
  );
}

export function EscolhaDoModelo({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (id: string) => void;
}) {
  const modelos = useModelos();
  return (
    <div className="space-y-1">
      <Label htmlFor="modelo-da-minuta">Modelo de peça (opcional)</Label>
      <select
        id="modelo-da-minuta"
        className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
        value={valor}
        disabled={!modelos.isSuccess}
        onChange={(e) => aoMudar(e.target.value)}
      >
        <option value="">
          {modelos.isPending
            ? "Lendo os modelos…"
            : modelos.isError
              ? "Não foi possível ler os modelos"
              : "Sem modelo (estrutura neutra)"}
        </option>
        {modelos.data?.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
    </div>
  );
}

export function CampoDeInstrucao({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (v: string) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor="instrucao-da-minuta">Instrução</Label>
      <textarea
        id="instrucao-da-minuta"
        maxLength={4000}
        rows={4}
        placeholder="O que a peça pede e o que destacar do caso"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}

export function CampoDoTitulo({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="space-y-1">
      <Label htmlFor="titulo-da-minuta">Título</Label>
      <Input
        id="titulo-da-minuta"
        maxLength={160}
        placeholder="Petição inicial"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}
