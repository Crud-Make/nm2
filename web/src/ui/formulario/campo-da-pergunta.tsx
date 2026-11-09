import { Input } from "../input";
import { CampoDeArquivo, CampoDeAssinatura } from "./campos-de-arquivo";
import type { PerguntaDaPagina, Valor } from "./respostas";

interface Props {
  pergunta: PerguntaDaPagina;
  valor: Valor | undefined;
  invalido: boolean;
  idDoAviso: string;
  aoMudar: (valor: Valor) => void;
}

const TIPO_DO_INPUT = {
  texto_curto: "text",
  data: "date",
  numero: "number",
  email: "email",
  telefone: "tel",
} as const;

const CAIXA_DE_TEXTO =
  "min-h-28 w-full rounded-lg border border-input bg-card px-3 py-2 text-base focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none aria-invalid:border-destructive sm:text-sm";

const texto = (valor: Valor | undefined) => (typeof valor === "string" ? valor : "");

// o campo de cada tipo; todo texto entra como texto (React escapa), nunca como HTML
export function CampoDaPergunta({ pergunta, valor, invalido, idDoAviso, aoMudar }: Props) {
  const aria = {
    "aria-invalid": invalido,
    "aria-describedby": invalido ? idDoAviso : undefined,
    "aria-required": pergunta.obrigatoria,
  };
  if (pergunta.tipo === "escolha_unica" || pergunta.tipo === "varias_escolhas") {
    return <Escolhas pergunta={pergunta} valor={valor} aoMudar={aoMudar} />;
  }
  if (pergunta.tipo === "pessoas")
    return <Pessoas pergunta={pergunta} valor={valor} aoMudar={aoMudar} />;
  if (pergunta.tipo === "arquivo") {
    return <CampoDeArquivo id={pergunta.id} valor={valor} aria={aria} aoMudar={aoMudar} />;
  }
  if (pergunta.tipo === "assinatura") {
    return (
      <CampoDeAssinatura id={pergunta.id} assinada={valor instanceof File} aoMudar={aoMudar} />
    );
  }
  if (pergunta.tipo === "informacao") return null;
  return (
    <CampoDeTexto
      id={pergunta.id}
      tipo={pergunta.tipo}
      valor={valor}
      aria={aria}
      aoMudar={aoMudar}
    />
  );
}

interface TextoProps {
  id: string;
  tipo: keyof typeof TIPO_DO_INPUT | "texto_longo";
  valor: Valor | undefined;
  aria: {
    "aria-invalid": boolean;
    "aria-describedby": string | undefined;
    "aria-required": boolean;
  };
  aoMudar: (valor: Valor) => void;
}

function CampoDeTexto({ id, tipo, valor, aria, aoMudar }: TextoProps) {
  if (tipo === "texto_longo") {
    return (
      <textarea
        id={id}
        className={CAIXA_DE_TEXTO}
        maxLength={5000}
        value={texto(valor)}
        onChange={(e) => aoMudar(e.target.value)}
        {...aria}
      />
    );
  }
  return (
    <Input
      id={id}
      type={TIPO_DO_INPUT[tipo]}
      inputMode={tipo === "numero" ? "decimal" : undefined}
      maxLength={tipo === "numero" || tipo === "data" ? undefined : 5000}
      className="h-11 text-base sm:text-sm"
      value={texto(valor)}
      onChange={(e) => aoMudar(e.target.value)}
      {...aria}
    />
  );
}

type ParteProps = Omit<Props, "invalido" | "idDoAviso">;

function marcadasDe(valor: Valor | undefined): string[] {
  if (Array.isArray(valor)) return valor;
  return typeof valor === "string" && valor !== "" ? [valor] : [];
}

function Escolhas({ pergunta, valor, aoMudar }: ParteProps) {
  const varias = pergunta.tipo === "varias_escolhas";
  return (
    <Marcar
      nome={pergunta.id}
      varias={varias}
      opcoes={(pergunta.opcoes ?? []).map((o) => ({ valor: o, rotulo: o }))}
      marcadas={marcadasDe(valor)}
      aoMudar={(marcadas) => aoMudar(varias ? marcadas : (marcadas[0] ?? ""))}
    />
  );
}

// a resposta de pessoas é sempre a lista de ids, com uma ou várias
function Pessoas({ pergunta, valor, aoMudar }: ParteProps) {
  const pessoas = pergunta.pessoasElegiveis ?? [];
  if (pessoas.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma pessoa da equipe disponível.</p>;
  }
  return (
    <Marcar
      nome={pergunta.id}
      varias={pergunta.varias === true}
      opcoes={pessoas.map((p) => ({ valor: p.id, rotulo: p.nome }))}
      marcadas={marcadasDe(valor)}
      aoMudar={aoMudar}
    />
  );
}

interface MarcarProps {
  nome: string;
  varias: boolean;
  opcoes: readonly { valor: string; rotulo: string }[];
  marcadas: readonly string[];
  aoMudar: (marcadas: string[]) => void;
}

function Marcar({ nome, varias, opcoes, marcadas, aoMudar }: MarcarProps) {
  const trocar = (v: string) => {
    if (!varias) return aoMudar([v]);
    aoMudar(marcadas.includes(v) ? marcadas.filter((x) => x !== v) : [...marcadas, v]);
  };
  return (
    <div className="flex flex-col gap-1">
      {opcoes.map((o) => (
        <label
          key={o.valor}
          className="flex min-h-11 items-center gap-3 rounded-lg border border-input px-3 text-base sm:text-sm"
        >
          <input
            type={varias ? "checkbox" : "radio"}
            name={nome}
            checked={marcadas.includes(o.valor)}
            onChange={() => trocar(o.valor)}
          />
          {o.rotulo}
        </label>
      ))}
    </div>
  );
}
