import { useState, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { motivoDoCaco, useAjustarDocumento, type PropostaDeAjuste } from "../api/caco";
import { FontesOficiais } from "./fontes-oficiais";
import type { Salvamento } from "./use-salvamento-automatico";

interface Props {
  id: string;
  salvamento: Salvamento;
  // o texto do editor; a proposta aparece no lugar dele
  children: ReactNode;
}

// spec 093, itens 15 a 17: pedir ao Caco que ajuste o documento inteiro
export function ComAjusteDoCaco({ id, salvamento, children }: Props) {
  const ajuste = useAjustarDocumento(id);
  if (ajuste.data !== undefined) {
    return (
      <PropostaDoAjuste proposta={ajuste.data} salvamento={salvamento} aoFechar={ajuste.reset} />
    );
  }
  return (
    <>
      {children}
      <PedirAjuste
        bloqueado={salvamento.pendente || salvamento.salvar.isPending}
        pendente={ajuste.isPending}
        erro={ajuste.isError ? motivoDoCaco(ajuste.error) : ""}
        aoPedir={(instrucao) => ajuste.mutate(instrucao)}
      />
    </>
  );
}

interface PedirProps {
  bloqueado: boolean;
  pendente: boolean;
  erro: string;
  aoPedir: (instrucao: string) => void;
}

function PedirAjuste({ bloqueado, pendente, erro, aoPedir }: PedirProps) {
  const [instrucao, setInstrucao] = useState("");
  const limpa = instrucao.trim();
  return (
    <form
      className="space-y-1.5 print:hidden"
      onSubmit={(e) => {
        e.preventDefault();
        if (limpa !== "") aoPedir(limpa);
      }}
    >
      <label htmlFor="pedido-de-ajuste" className="text-xs font-medium text-muted-foreground">
        Pedir ajuste ao Caco
      </label>
      <div className="flex items-end gap-2">
        <textarea
          id="pedido-de-ajuste"
          rows={1}
          value={instrucao}
          onChange={(e) => setInstrucao(e.target.value)}
          placeholder="Ex.: o valor da causa é R$ 15.000,00; tire o pedido de justiça gratuita"
          className="[field-sizing:content] max-h-24 min-h-8 w-full resize-none rounded-lg border border-input bg-card px-3 py-2 text-sm"
        />
        <Button
          type="submit"
          className="h-8 shrink-0"
          disabled={bloqueado || pendente || limpa === ""}
        >
          Ajustar documento
        </Button>
      </div>
      <Situacao bloqueado={bloqueado} pendente={pendente} erro={erro} />
    </form>
  );
}

function Situacao({ bloqueado, pendente, erro }: Omit<PedirProps, "aoPedir">) {
  if (pendente) {
    return (
      <p role="status" className="text-xs text-texto-2">
        O Caco está ajustando o documento…
      </p>
    );
  }
  if (erro !== "") {
    return (
      <p role="alert" className="text-xs text-destructive">
        {erro}
      </p>
    );
  }
  if (bloqueado)
    return <p className="text-xs text-muted-foreground">Salve antes de pedir ajuste</p>;
  return null;
}

interface PropostaProps {
  proposta: PropostaDeAjuste;
  salvamento: Salvamento;
  aoFechar: () => void;
}

function PropostaDoAjuste({ proposta: p, salvamento: e, aoFechar }: PropostaProps) {
  const [erro, setErro] = useState("");
  const aplicar = () => {
    setErro("");
    e.gravar(e.status, { conteudo: p.conteudo, versao: p.versao })
      .then(aoFechar)
      .catch((falha: unknown) =>
        setErro(
          ehStatus(falha, 409)
            ? "O documento mudou enquanto o Caco ajustava; peça de novo"
            : "Não foi possível aplicar o ajuste. Tente de novo.",
        ),
      );
  };
  return (
    <section aria-label="Ajuste proposto pelo Caco" className="space-y-2">
      {p.resumo !== undefined && <p className="text-sm font-medium">{p.resumo}</p>}
      <FontesOficiais fontes={p.fontes} indisponivel={p.pesquisaWebIndisponivel} />
      <pre
        aria-label="Documento ajustado"
        className="max-h-[420px] min-h-[200px] overflow-y-auto rounded-lg border border-input bg-muted/40 p-3 font-mono text-xs whitespace-pre-wrap"
      >
        {p.conteudo}
      </pre>
      {erro !== "" && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <div className="flex gap-2">
        <Button className="h-8" disabled={e.salvar.isPending} onClick={aplicar}>
          {e.salvar.isPending ? "Aplicando…" : "Aplicar ajuste"}
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoFechar}>
          Descartar
        </Button>
      </div>
    </section>
  );
}
