import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { mensagemDoErro } from "../api/registros";
import { useContatos, useRegistrarContato } from "../api/testemunhas";
import { TIPOS_DE_CONTATO, type TipoContato } from "../rotulos";

const DATA_HORA = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

function ehTipo(valor: string): valor is TipoContato {
  return valor in TIPOS_DE_CONTATO;
}

function SeletorDeTipo(p: { tipo: TipoContato; aoTrocar: (t: TipoContato) => void }) {
  return (
    <select
      aria-label="Tipo de contato"
      value={p.tipo}
      onChange={(e) => ehTipo(e.target.value) && p.aoTrocar(e.target.value)}
      className="h-8 w-[120px] shrink-0 rounded-lg border border-input bg-card px-2 text-xs"
    >
      {Object.entries(TIPOS_DE_CONTATO).map(([valor, rotulo]) => (
        <option key={valor} value={valor}>
          {rotulo}
        </option>
      ))}
    </select>
  );
}

function NovoContato({ testemunhaId }: { testemunhaId: string }) {
  const [tipo, setTipo] = useState<TipoContato>("whatsapp");
  const [resumo, setResumo] = useState("");
  const registrar = useRegistrarContato(testemunhaId);
  const vazio = resumo.trim() === "";
  const enviar = () => {
    if (vazio || registrar.isPending) return;
    registrar.mutate({ tipo, resumo: resumo.trim() }, { onSuccess: () => setResumo("") });
  };
  return (
    <div className="mb-2 space-y-1">
      <div className="flex gap-1.5">
        <SeletorDeTipo tipo={tipo} aoTrocar={setTipo} />
        <Input
          aria-label="Resumo do contato"
          value={resumo}
          maxLength={2000}
          onChange={(e) => setResumo(e.target.value)}
          onKeyDown={(e) => e.key === "Enter" && enviar()}
          placeholder="Resumo do contato..."
          className="h-8 text-xs"
        />
        <Button
          variante="contorno"
          className="h-8 shrink-0 px-3 text-xs"
          onClick={enviar}
          disabled={vazio || registrar.isPending}
        >
          Registrar
        </Button>
      </div>
      {registrar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(registrar.error, "Não foi possível registrar o contato.")}
        </p>
      )}
    </div>
  );
}

function Historico({ testemunhaId }: { testemunhaId: string }) {
  const contatos = useContatos(testemunhaId);
  if (contatos.isPending) return <Esqueleto className="h-8 w-full" />;
  if (contatos.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o histórico."
        aoTentar={() => void contatos.refetch()}
      />
    );
  }
  if (contatos.data.length === 0) {
    return <p className="py-1 text-xs text-muted-foreground">Nenhum contato registrado ainda.</p>;
  }
  return (
    <ul className="space-y-1.5">
      {contatos.data.map((c) => (
        <li key={c.id} className="border-l-2 border-border py-0.5 pl-2.5 text-xs">
          <span className="mr-1.5 rounded border px-1 text-[10px]">{TIPOS_DE_CONTATO[c.tipo]}</span>
          {c.resumo}
          <p className="mt-0.5 text-[10px] text-muted-foreground">
            {c.autor.nome} · {DATA_HORA.format(new Date(c.criadoEm))}
          </p>
        </li>
      ))}
    </ul>
  );
}

export function ContatosDaTestemunha({ testemunhaId }: { testemunhaId: string }) {
  return (
    <div>
      <p className="mb-1.5 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
        Histórico de contatos
      </p>
      <NovoContato testemunhaId={testemunhaId} />
      <Historico testemunhaId={testemunhaId} />
    </div>
  );
}
