import type { FormEvent } from "react";

import { Input } from "@/ui/input";

import { mensagemDoErro, useSalvarAcordo, type Acordo as DadosDoAcordo } from "../api/registros";
import {
  Campo,
  CampoSimNao,
  CampoTexto,
  lerNumero,
  lerSimNao,
  lerTexto,
  Rodape,
} from "./campos-do-registro";

function Valor({ id, rotulo, valor }: { id: string; rotulo: string; valor: number | null }) {
  return (
    <Campo id={id} rotulo={rotulo}>
      <Input
        id={id}
        name={id}
        type="number"
        min={0}
        step="0.01"
        defaultValue={valor ?? ""}
        placeholder="0,00"
      />
    </Campo>
  );
}

function Campos({ acordo }: { acordo: DadosDoAcordo }) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <CampoSimNao
        id="possuiProposta"
        rotulo="Cliente possui proposta de acordo?"
        valor={acordo.possuiProposta}
        sim="Sim, possui proposta"
        nao="Não possui proposta"
      />
      <CampoSimNao
        id="clienteAutoriza"
        rotulo="Cliente autoriza negociação?"
        valor={acordo.clienteAutorizaNegociacao}
        sim="Sim, autoriza"
        nao="Não autoriza"
      />
      <Valor id="valorMinimo" rotulo="Valor mínimo aceitável (R$)" valor={acordo.valorMinimo} />
      <Valor
        id="valorMaximo"
        rotulo="Valor máximo / de referência (R$)"
        valor={acordo.valorMaximo}
      />
    </div>
  );
}

// AcordoConciliacaoCard.tsx do NM ONE (spec 033, itens 21 e 22)
export function Acordo({ id, acordo }: { id: string; acordo: DadosDoAcordo }) {
  const salvar = useSalvarAcordo(id);
  const enviar = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const d = new FormData(e.currentTarget);
    salvar.mutate({
      possuiProposta: lerSimNao(d, "possuiProposta"),
      clienteAutorizaNegociacao: lerSimNao(d, "clienteAutoriza"),
      valorMinimo: lerNumero(d, "valorMinimo"),
      valorMaximo: lerNumero(d, "valorMaximo"),
      observacoes: lerTexto(d, "obsAcordo"),
    });
  };
  return (
    <form onSubmit={enviar} className="space-y-4 rounded-lg border bg-card p-4">
      <h3 className="text-sm font-semibold">Proposta de acordo</h3>
      <Campos acordo={acordo} />
      <CampoTexto
        id="obsAcordo"
        rotulo="Observações sobre a negociação"
        valor={acordo.observacoes}
        altura="min-h-[70px]"
      />
      <Rodape
        pendente={salvar.isPending}
        sucesso={salvar.isSuccess ? "Dados do acordo salvos!" : undefined}
        erro={salvar.isError ? mensagemDoErro(salvar.error, "Não foi possível salvar.") : undefined}
      />
    </form>
  );
}
