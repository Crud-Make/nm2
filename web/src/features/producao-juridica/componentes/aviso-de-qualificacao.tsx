import type { components } from "@/api/esquema";

import { usePastaDoCliente } from "../api/selecao";

type Pasta = components["schemas"]["PastaCliente"];

// os campos da qualificação que quase toda peça usa (AvisoQualificacao.tsx do NM ONE)
const CAMPOS = [
  { rotulo: "CPF/CNPJ", ler: (p: Pasta) => p.cpfCnpj },
  { rotulo: "RG", ler: (p: Pasta) => p.rg },
  { rotulo: "Endereço", ler: (p: Pasta) => p.endereco },
  { rotulo: "CEP", ler: (p: Pasta) => p.cep },
  { rotulo: "Estado civil", ler: (p: Pasta) => p.estadoCivil },
  { rotulo: "Profissão", ler: (p: Pasta) => p.profissao },
] as const;

export function conferirQualificacao(pasta: Pasta) {
  const tem = (valor: string | undefined) => valor !== undefined && valor.trim() !== "";
  return {
    preenchidos: CAMPOS.filter((c) => tem(c.ler(pasta))).map((c) => c.rotulo),
    faltando: CAMPOS.filter((c) => !tem(c.ler(pasta))).map((c) => c.rotulo),
  };
}

interface Props {
  clienteId: string;
  preencher: boolean;
  aoMudar: (preencher: boolean) => void;
}

// nunca preenche escondido: mostra o que a pasta tem e a decisão fica com quem redige
export function AvisoDeQualificacao({ clienteId, preencher, aoMudar }: Props) {
  const consulta = usePastaDoCliente(clienteId);
  if (clienteId === "") return null;
  if (consulta.isPending) {
    return <p className="mt-4 text-xs text-muted-foreground">Lendo a pasta do cliente…</p>;
  }
  if (consulta.isError) return <ErroDaPasta aoTentar={() => void consulta.refetch()} />;
  const { preenchidos, faltando } = conferirQualificacao(consulta.data);
  if (preenchidos.length === 0) {
    return (
      <p className="mt-4 rounded-lg bg-muted/40 p-3 text-xs text-muted-foreground">
        <span className="font-medium text-foreground">{consulta.data.nome}</span> ainda não tem
        qualificação cadastrada na pasta. Os campos vão sair marcados entre colchetes para você
        completar na revisão.
      </p>
    );
  }
  return (
    <div className="mt-4 space-y-2.5 rounded-lg bg-muted/40 p-3">
      <Interruptor preencher={preencher} aoMudar={aoMudar} />
      <Campos preenchidos={preenchidos} faltando={faltando} />
      {!preencher && (
        <p className="text-[11px] text-muted-foreground">
          Desligado: os campos saem como <span className="font-mono">[cliente_cpf_cnpj]</span> para
          você preencher à mão.
        </p>
      )}
    </div>
  );
}

function ErroDaPasta({ aoTentar }: { aoTentar: () => void }) {
  return (
    <p role="alert" className="mt-4 text-xs text-destructive">
      Não foi possível ler a pasta do cliente.{" "}
      <button type="button" className="underline" onClick={aoTentar}>
        Tentar de novo
      </button>
    </p>
  );
}

function Interruptor({ preencher, aoMudar }: Omit<Props, "clienteId">) {
  return (
    <label className="flex items-start justify-between gap-3 text-xs">
      <span>
        <span className="font-medium">Este cliente já tem dados na pasta.</span>{" "}
        <span className="text-muted-foreground">
          Quer preencher a qualificação automaticamente?
        </span>
      </span>
      <input
        type="checkbox"
        role="switch"
        aria-label="Preencher a qualificação"
        checked={preencher}
        onChange={(e) => aoMudar(e.target.checked)}
        className="mt-0.5 shrink-0"
      />
    </label>
  );
}

function Campos({ preenchidos, faltando }: { preenchidos: string[]; faltando: string[] }) {
  return (
    <ul className="flex flex-wrap gap-1.5">
      {preenchidos.map((r) => (
        <li key={r} className="rounded-md border px-2 py-0.5 text-[11px]">
          {r}
        </li>
      ))}
      {faltando.map((r) => (
        <li key={r} className="rounded-md border px-2 py-0.5 text-[11px] text-muted-foreground">
          {r} — em branco
        </li>
      ))}
    </ul>
  );
}
