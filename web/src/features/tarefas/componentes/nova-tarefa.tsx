import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { Campo as NomeDoCampo } from "./envio";
import { useEnvio } from "./envio";
import { Campo, TEXTO } from "./campo";
import { Icone } from "./icones";
import { SeletorDePrioridade, SeletorDeResponsavel } from "./seletores";
import { Vinculos, type Escolha } from "./vinculos";

function Fundo(p: { aoFechar: () => void; children: ReactNode }) {
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      onKeyDown={(e) => e.key === "Escape" && p.aoFechar()}
    >
      {p.children}
    </div>
  );
}

function Detalhes(p: { euId?: string; erroDe: (campo: NomeDoCampo) => string | undefined }) {
  return (
    <div className="grid gap-4 sm:grid-cols-3">
      <Campo id="responsavelId" rotulo="Responsável" erro={p.erroDe("responsavel")}>
        <SeletorDeResponsavel inicial={p.euId} erro={p.erroDe("responsavel")} />
      </Campo>
      <Campo id="prioridade" rotulo="Prioridade" erro={p.erroDe("prioridade")}>
        <SeletorDePrioridade />
      </Campo>
      <Campo id="prazo" rotulo="Prazo" erro={p.erroDe("prazo")}>
        <Input
          id="prazo"
          name="prazo"
          type="datetime-local"
          aria-invalid={p.erroDe("prazo") !== undefined}
        />
      </Campo>
    </div>
  );
}

function Descricao({ erro }: { erro?: string }) {
  return (
    <Campo id="descricao" rotulo="Descrição *" erro={erro}>
      <textarea
        id="descricao"
        name="descricao"
        className={TEXTO}
        placeholder="O que precisa ser feito"
        aria-invalid={erro !== undefined}
      />
    </Campo>
  );
}

function Rodape(p: { enviando: boolean; aoFechar: () => void }) {
  return (
    <div className="flex justify-end gap-2 pt-2">
      <Button variante="contorno" onClick={p.aoFechar}>
        Cancelar
      </Button>
      <Button type="submit" disabled={p.enviando}>
        {p.enviando ? "Criando..." : "Criar tarefa"}
      </Button>
    </div>
  );
}

export function NovaTarefa(p: { euId?: string; aoFechar: () => void }) {
  const [cliente, setCliente] = useState<Escolha>();
  const [processo, setProcesso] = useState<Escolha>();
  const { enviar, erroDe, enviando } = useEnvio(p.aoFechar, cliente?.id, processo?.id);
  return (
    <Fundo aoFechar={p.aoFechar}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-nova-tarefa"
        noValidate
        onSubmit={enviar}
        className="max-h-[85vh] w-full max-w-lg space-y-4 overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante"
      >
        <h2 id="titulo-nova-tarefa" className="flex items-center gap-2 text-lg font-semibold">
          <Icone nome="lista" /> Nova Tarefa
        </h2>
        <Descricao erro={erroDe("descricao")} />
        <Vinculos
          cliente={cliente}
          processo={processo}
          aoCliente={setCliente}
          aoProcesso={setProcesso}
          erroCliente={erroDe("cliente")}
          erroProcesso={erroDe("processo")}
        />
        <Detalhes euId={p.euId} erroDe={erroDe} />
        {erroDe("geral") !== undefined && (
          <p role="alert" className="text-sm text-destructive">
            {erroDe("geral")}
          </p>
        )}
        <Rodape enviando={enviando} aoFechar={p.aoFechar} />
      </form>
    </Fundo>
  );
}
