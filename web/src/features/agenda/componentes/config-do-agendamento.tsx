import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  type ConfigAgendamento,
  useConfigAgendamento,
  useSalvarConfigAgendamento,
} from "../api/config";
import { CamposDoAgendamento } from "./campos-do-agendamento";

// painel "Agendamento pelo cliente" (spec 047 parte A): todos leem, só admin salva
export function ConfigDoAgendamento({ admin }: { admin: boolean }) {
  const consulta = useConfigAgendamento();
  return (
    <section aria-labelledby="titulo-agendamento" className="space-y-3 border-t pt-4">
      <h2 id="titulo-agendamento" className="text-base font-semibold">
        Agendamento pelo cliente
      </h2>
      <p className="text-sm text-muted-foreground">
        A IA envia ao cliente um link com os horários livres dentro destas regras.
        {admin ? "" : " Só o administrador altera."}
      </p>
      {consulta.isPending && (
        <Carregando rotulo="Lendo a configuração do agendamento">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não foi possível ler a configuração do agendamento."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.isSuccess && <Formulario inicial={consulta.data} admin={admin} />}
    </section>
  );
}

function Formulario({ inicial, admin }: { inicial: ConfigAgendamento; admin: boolean }) {
  const [config, setConfig] = useState(inicial);
  const salvar = useSalvarConfigAgendamento();
  const mudar = (mudanca: Partial<ConfigAgendamento>) => {
    salvar.reset();
    setConfig((atual) => ({ ...atual, ...mudanca }));
  };
  return (
    <form
      className="space-y-4"
      onSubmit={(evento) => {
        evento.preventDefault();
        salvar.mutate(config);
      }}
    >
      {config.endereco.trim() === "" && (
        <p role="alert" className="rounded-lg bg-atencao-fundo p-3 text-sm text-atencao">
          Sem endereço do escritório o link de agendamento não é gerado.
        </p>
      )}
      <fieldset disabled={!admin} className="space-y-4">
        <CamposDoAgendamento config={config} mudar={mudar} />
      </fieldset>
      {admin && <Rodape salvar={salvar} />}
    </form>
  );
}

function Rodape({ salvar }: { salvar: ReturnType<typeof useSalvarConfigAgendamento> }) {
  return (
    <div className="flex items-center gap-3">
      <Button type="submit" disabled={salvar.isPending}>
        {salvar.isPending ? "Salvando…" : "Salvar agendamento"}
      </Button>
      {salvar.isSuccess && (
        <p role="status" className="text-sm">
          Salvo.
        </p>
      )}
      {salvar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDeErro(salvar.error)}
        </p>
      )}
    </div>
  );
}

function mensagemDeErro(erro: unknown): string {
  if (ehStatus(erro, 403)) return "Só o administrador pode alterar o agendamento.";
  if (ehStatus(erro, 400) || ehStatus(erro, 422)) {
    return "Algum campo está fora do permitido. Confira horários e números.";
  }
  return "Não foi possível salvar. Tente de novo.";
}
