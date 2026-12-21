import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useDecidirFotografia, type Decisao } from "../api/fotografias";
import type { Fotografia } from "../api/tipos";

const PERGUNTAS: Record<Decisao, string> = {
  validar: "Validar esta fotografia? Ela passa a poder ser consultada.",
  rejeitar: "Rejeitar esta fotografia? Ela nunca será consultada.",
  tornar_referencia:
    "Tornar esta fotografia a referência? As consultas passam a usá-la por padrão.",
};

const ROTULOS: Record<Decisao, string> = {
  validar: "Validar fotografia",
  rejeitar: "Rejeitar fotografia",
  tornar_referencia: "Tornar referência",
};

// spec 094, cenário 6: carregada → validada ou rejeitada; validada pode virar a referência
function possiveis(f: Fotografia): Decisao[] {
  if (f.estado === "carregada") return ["validar", "rejeitar"];
  if (f.estado === "validada" && !f.referencia) return ["tornar_referencia"];
  return [];
}

export function DecisaoDaFotografia({ f }: { f: Fotografia }) {
  const [escolhida, setEscolhida] = useState<Decisao>();
  const [motivo, setMotivo] = useState("");
  const decidir = useDecidirFotografia(f.id);
  const acoes = possiveis(f);
  if (acoes.length === 0) return null;
  const confirmar = (d: Decisao) =>
    decidir.mutate(
      { decisao: d, ...(motivo.trim() === "" ? {} : { motivo: motivo.trim() }) },
      { onSuccess: () => setEscolhida(undefined) },
    );
  return (
    <div className="space-y-2">
      <Acoes acoes={acoes} ocupado={decidir.isPending} aoEscolher={setEscolhida} />
      {escolhida !== undefined && (
        <Confirmacao
          decisao={escolhida}
          ocupado={decidir.isPending}
          motivo={motivo}
          aoMudarMotivo={setMotivo}
          aoConfirmar={() => confirmar(escolhida)}
          aoCancelar={() => setEscolhida(undefined)}
        />
      )}
      {decidir.isError && (
        <p role="alert" className="text-sm text-destructive">
          {decidir.error.message}
        </p>
      )}
    </div>
  );
}

function Acoes(p: { acoes: Decisao[]; ocupado: boolean; aoEscolher: (d: Decisao) => void }) {
  return (
    <div className="flex flex-wrap gap-2">
      {p.acoes.map((d) => (
        <Button
          key={d}
          variante={d === "rejeitar" ? "contorno" : "padrao"}
          disabled={p.ocupado}
          onClick={() => p.aoEscolher(d)}
        >
          {ROTULOS[d]}
        </Button>
      ))}
    </div>
  );
}

interface PropsDaConfirmacao {
  decisao: Decisao;
  ocupado: boolean;
  motivo: string;
  aoMudarMotivo: (m: string) => void;
  aoConfirmar: () => void;
  aoCancelar: () => void;
}

function Confirmacao(p: PropsDaConfirmacao) {
  const semMotivo = p.decisao === "rejeitar" && p.motivo.trim() === "";
  return (
    <div className="max-w-xl space-y-2 border-l-2 border-[#0045d5] pl-3">
      <p className="text-sm">{PERGUNTAS[p.decisao]}</p>
      {p.decisao === "rejeitar" && (
        <Input
          aria-label="Motivo da rejeição"
          placeholder="Motivo da rejeição"
          maxLength={500}
          value={p.motivo}
          onChange={(e) => p.aoMudarMotivo(e.target.value)}
        />
      )}
      <div className="flex gap-2">
        <Button disabled={p.ocupado || semMotivo} onClick={p.aoConfirmar}>
          {p.ocupado ? "Gravando…" : `Confirmar: ${ROTULOS[p.decisao].toLowerCase()}`}
        </Button>
        <Button variante="fantasma" onClick={p.aoCancelar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
