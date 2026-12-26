import { cn } from "cn";

import type { ResultadoCalculo } from "../../api/planilha";
import { dataBr } from "../../formatacao";

type ItemDoResumo = ResultadoCalculo["resumo"][number];

// a linha de situação do resumo (prescrição consumada ou não, benefício vedado), pela chave
const CHAVES_DE_STATUS = ["status", "situacao"];

export function ehLinhaDeStatus(item: ItemDoResumo): boolean {
  return item.tipo === "texto" && CHAVES_DE_STATUS.includes(item.chave);
}

type Tom = "certo" | "atencao" | "erro" | "neutro";

// a cor só reforça o que o texto já diz: verde, âmbar ou vermelho, nunca sozinha
function tomDo(texto: string): Tom {
  const t = texto.trim().toLowerCase();
  if (/^(não|nao) consumada/.test(t)) return "atencao";
  if (/^(consumada|prescrita|extinta)/.test(t)) return "certo";
  if (/vedad/.test(t)) return "erro";
  return "neutro";
}

const CLASSE: Record<Tom, string> = {
  certo:
    "border-emerald-600 text-emerald-700 [[data-tema=escuro]_&]:border-emerald-400 [[data-tema=escuro]_&]:text-emerald-400",
  atencao: "border-atencao text-atencao",
  erro: "border-destructive text-destructive",
  neutro: "border-border",
};

// o motor escreve o texto; data que venha AAAA-MM-DD dentro dele aparece dd/mm/aaaa
export function textoDoStatus(valor: string): string {
  return valor.replace(/\b(\d{4})-(\d{2})-(\d{2})\b/g, (iso) => dataBr(iso));
}

export function LinhaDeStatus({ item }: { item: ItemDoResumo }) {
  const texto = textoDoStatus(item.valor);
  return (
    <p
      role="status"
      className={cn(
        "border-l-[3px] py-0.5 pl-3 text-[15px] font-semibold tabular-nums",
        CLASSE[tomDo(texto)],
      )}
    >
      <span className="sr-only">{item.rotulo}: </span>
      {texto}
    </p>
  );
}

const EM_CONFERENCIA =
  "Em conferência: este tipo ainda não tem gabarito oficial. Confira antes de juntar.";

// os avisos uma vez só: o "em conferência" entra na frente se o motor ainda não disse
export function avisosDoResultado(r: ResultadoCalculo): string[] {
  const conferencia =
    r.situacao === "em_conferencia" && !r.avisos.some((a) => /^em conferência/i.test(a));
  return conferencia ? [EM_CONFERENCIA, ...r.avisos] : r.avisos;
}
