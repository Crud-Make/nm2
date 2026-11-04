import type { FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { mensagemDoErro, useSalvarPos, type PosAudiencia as DadosDoPos } from "../api/registros";
import {
  Campo,
  CampoSimNao,
  CampoTexto,
  lerSimNao,
  lerTexto,
  Rodape,
  SELETOR,
} from "./campos-do-registro";

function Campos({ pos }: { pos: DadosDoPos }) {
  return (
    <>
      <CampoTexto
        id="resultado"
        rotulo="O que aconteceu / resultado"
        valor={pos.resultado}
        altura="min-h-[80px]"
        placeholder="Sentença, acordo, adiamento, produção de prova, determinação judicial..."
      />
      <CampoSimNao
        id="houveAcordo"
        rotulo="Houve acordo?"
        valor={pos.houveAcordo}
        sim="Sim, houve acordo"
        nao="Não houve acordo"
        className={`${SELETOR} sm:w-64`}
      />
      <div className="grid gap-4 sm:grid-cols-[1fr_auto]">
        <CampoTexto
          id="proximaProvidencia"
          rotulo="Próxima providência"
          valor={pos.proximaProvidencia}
          altura="min-h-[60px]"
        />
        <Campo id="prazo" rotulo="Prazo">
          <Input
            id="prazo"
            name="prazo"
            type="date"
            defaultValue={pos.prazoProximaProvidencia ?? ""}
            className="sm:w-40"
          />
        </Campo>
      </div>
      <CampoTexto id="obsPos" rotulo="Observações" valor={pos.observacoes} altura="min-h-[60px]" />
    </>
  );
}

// PosAudienciaCard.tsx do NM ONE (spec 033, itens 23 e 24); salvar não muda o status
export function PosAudiencia({ id, pos }: { id: string; pos: DadosDoPos }) {
  const salvar = useSalvarPos(id);
  const enviar = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const d = new FormData(e.currentTarget);
    salvar.mutate({
      resultado: lerTexto(d, "resultado"),
      houveAcordo: lerSimNao(d, "houveAcordo"),
      proximaProvidencia: lerTexto(d, "proximaProvidencia"),
      prazoProximaProvidencia: lerTexto(d, "prazo"),
      observacoes: lerTexto(d, "obsPos"),
    });
  };
  return (
    <form onSubmit={enviar} className="space-y-4 rounded-lg border bg-card p-4">
      <h3 className="text-sm font-semibold">Pós-audiência</h3>
      <Campos pos={pos} />
      <Rodape
        pendente={salvar.isPending}
        sucesso={salvar.isSuccess ? "Registro pós-audiência salvo!" : undefined}
        erro={salvar.isError ? mensagemDoErro(salvar.error, "Não foi possível salvar.") : undefined}
      >
        <Button
          variante="contorno"
          className="h-8 px-3"
          disabled
          title="Depende do módulo Tarefas, ainda não disponível"
        >
          Criar tarefa com este prazo
        </Button>
      </Rodape>
    </form>
  );
}
