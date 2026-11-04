import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useAgendar } from "../api/entrevistas";
import { instante } from "../formatacao";
import { mensagemDaAcao } from "../mensagens";

interface Horario {
  data: string;
  inicio: string;
  fim: string;
  link: string;
}

function erroDoAgendamento(d: Horario): string | undefined {
  if (d.data === "" || d.inicio === "" || d.fim === "") return "Informe a data e os horários.";
  if (d.fim <= d.inicio) return "O fim precisa ser depois do início.";
  if (!d.link.startsWith("https://")) return "O link da reunião começa com https://";
  return undefined;
}

function lerHorario(f: FormData): Horario {
  const ler = (campo: string) => String(f.get(campo) ?? "").trim();
  return { data: ler("data"), inicio: ler("inicio"), fim: ler("fim"), link: ler("link") };
}

export function Agendar({ candidatoId }: { candidatoId: string }) {
  const agendar = useAgendar(candidatoId);
  const [local, setLocal] = useState<string>();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const d = lerHorario(new FormData(evento.currentTarget));
    const invalido = erroDoAgendamento(d);
    setLocal(invalido);
    if (invalido !== undefined) return;
    agendar.mutate({
      inicio: instante(d.data, d.inicio),
      fim: instante(d.data, d.fim),
      linkReuniao: d.link,
    });
  };
  const erro =
    local ??
    (agendar.isError
      ? mensagemDaAcao(agendar.error, "Não foi possível agendar. Tente de novo.")
      : undefined);
  return (
    <form noValidate onSubmit={enviar} className="space-y-3 border-t pt-4">
      <h3 className="text-sm font-semibold">Agendar entrevista</h3>
      <CamposDoHorario />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <Button type="submit" disabled={agendar.isPending}>
        {agendar.isPending ? "Agendando..." : "Agendar entrevista"}
      </Button>
    </form>
  );
}

function CamposDoHorario() {
  return (
    <>
      <div className="grid grid-cols-3 gap-2">
        <label className="col-span-3 block space-y-1.5 sm:col-span-1">
          <span className="text-xs text-muted-foreground">Data</span>
          <Input name="data" type="date" />
        </label>
        <label className="block space-y-1.5">
          <span className="text-xs text-muted-foreground">Início</span>
          <Input name="inicio" type="time" />
        </label>
        <label className="block space-y-1.5">
          <span className="text-xs text-muted-foreground">Fim</span>
          <Input name="fim" type="time" />
        </label>
      </div>
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">Link da reunião</span>
        <Input name="link" type="url" maxLength={500} placeholder="https://meet.google.com/..." />
      </label>
    </>
  );
}
