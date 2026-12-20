import { Label } from "@/ui/label";

import {
  tipoCalculavel,
  type AreaDoCalculo,
  type CatalogoDeCalculos,
  type TipoDeCalculo,
} from "../../api/planilha";
import { dataBr, mesNumerico } from "../../formatacao";

const NOME_DA_AREA: Record<AreaDoCalculo, string> = {
  previdenciario: "Previdenciário",
  familia: "Família",
  civel: "Cível",
  trabalhista: "Trabalhista",
  criminal: "Criminal",
};

const AREAS = Object.keys(NOME_DA_AREA).filter((a): a is AreaDoCalculo => a in NOME_DA_AREA);

// o que o tipo ainda não faz vai escrito na própria opção, desabilitada
function rotuloDaOpcao(t: TipoDeCalculo): string {
  if (tipoCalculavel(t.tipo) === null) return `${t.nome} — ainda não calcula pela tela`;
  return t.situacao === "em_conferencia" ? `${t.nome} (em conferência)` : t.nome;
}

type Props = {
  catalogo: CatalogoDeCalculos;
  tipo: TipoDeCalculo;
  aoTrocar: (tipo: string) => void;
};

// tipos agrupados pela área do direito, na ordem do catálogo dentro de cada área
export function EscolhaDoTipo({ catalogo, tipo, aoTrocar }: Props) {
  const areas = AREAS.filter((a) => catalogo.itens.some((t) => t.area === a));
  return (
    <div className="space-y-2">
      <Label htmlFor="calculo-tipo" className="text-xs">
        Tipo de cálculo
      </Label>
      <select
        id="calculo-tipo"
        value={tipo.tipo}
        onChange={(e) => aoTrocar(e.target.value)}
        className="h-9 w-full rounded-lg border border-input bg-card px-3 text-sm"
      >
        {areas.map((a) => (
          <optgroup key={a} label={NOME_DA_AREA[a]}>
            {catalogo.itens
              .filter((t) => t.area === a)
              .map((t) => (
                <option key={t.tipo} value={t.tipo} disabled={tipoCalculavel(t.tipo) === null}>
                  {rotuloDaOpcao(t)}
                </option>
              ))}
          </optgroup>
        ))}
      </select>
      <p className="text-[11px] text-muted-foreground tabular-nums">
        {NOME_DA_AREA[tipo.area]} · regras de {dataBr(tipo.versaoRegras)}
        {tipo.situacao === "em_conferencia" && (
          <span className="text-atencao">
            {" "}
            · em conferência: ainda sem gabarito oficial; confira o valor antes de juntar
          </span>
        )}
      </p>
      <IndicesDesatualizados catalogo={catalogo} />
    </div>
  );
}

function IndicesDesatualizados({ catalogo }: { catalogo: CatalogoDeCalculos }) {
  if (!catalogo.indicesDesatualizados) return null;
  return (
    <p role="status" className="rounded-md bg-atencao-fundo px-3 py-2 text-xs text-atencao">
      Os índices do Banco Central estão desatualizados
      {catalogo.ultimoMesDeIndices != null &&
        ` (o último mês importado é ${mesNumerico(catalogo.ultimoMesDeIndices)})`}
      . A conta não passa desse mês.
    </p>
  );
}
