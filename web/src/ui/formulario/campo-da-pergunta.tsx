import { Input } from "../input";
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
  if (pergunta.tipo === "texto_longo") {
    return (
      <textarea
        id={pergunta.id}
        className={CAIXA_DE_TEXTO}
        maxLength={5000}
        value={typeof valor === "string" ? valor : ""}
        onChange={(e) => aoMudar(e.target.value)}
        {...aria}
      />
    );
  }
  if (pergunta.tipo === "informacao") return null;
  return (
    <Input
      id={pergunta.id}
      type={TIPO_DO_INPUT[pergunta.tipo]}
      inputMode={pergunta.tipo === "numero" ? "decimal" : undefined}
      maxLength={pergunta.tipo === "numero" || pergunta.tipo === "data" ? undefined : 5000}
      className="h-11 text-base sm:text-sm"
      value={typeof valor === "string" ? valor : ""}
      onChange={(e) => aoMudar(e.target.value)}
      {...aria}
    />
  );
}

function Escolhas({ pergunta, valor, aoMudar }: Omit<Props, "invalido" | "idDoAviso">) {
  const varias = pergunta.tipo === "varias_escolhas";
  const marcadas = Array.isArray(valor) ? valor : typeof valor === "string" ? [valor] : [];
  const trocar = (opcao: string) => {
    if (!varias) return aoMudar(opcao);
    aoMudar(marcadas.includes(opcao) ? marcadas.filter((o) => o !== opcao) : [...marcadas, opcao]);
  };
  return (
    <div className="flex flex-col gap-1">
      {(pergunta.opcoes ?? []).map((opcao) => (
        <label
          key={opcao}
          className="flex min-h-11 items-center gap-3 rounded-lg border border-input px-3 text-base sm:text-sm"
        >
          <input
            type={varias ? "checkbox" : "radio"}
            name={pergunta.id}
            checked={marcadas.includes(opcao)}
            onChange={() => trocar(opcao)}
          />
          {opcao}
        </label>
      ))}
    </div>
  );
}
