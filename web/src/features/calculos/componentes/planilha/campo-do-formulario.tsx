import { cn } from "cn";

import type { CampoDoCalculo } from "../../api/planilha";
import type { Peca } from "./agrupar";
import { chaveDoItem, type ItemDoGrupo } from "./blocos";
import { CampoLista } from "./lista-do-calculo";
import { PenaEmLinha } from "./pena-do-formulario";
import { POR_TIPO } from "./por-tipo";
import type { Erros, Valor, Valores } from "./valores";

type Props = {
  campo: CampoDoCalculo;
  valor: Valor;
  erros: Erros;
  aoMudar: (v: Valor) => void;
};

export function CampoDoFormulario({ campo, valor, erros, aoMudar }: Props) {
  if (campo.tipo === "lista") {
    return <CampoLista campo={campo} valor={valor} erros={erros} aoMudar={aoMudar} />;
  }
  const Componente = POR_TIPO[campo.tipo];
  return (
    <div className={cn("min-w-0", temOpcaoLonga(campo) && "sm:col-span-2")}>
      <Componente
        campo={campo}
        id={`calculo-${campo.chave}`}
        valor={Array.isArray(valor) ? "" : valor}
        erro={erros[campo.chave]}
        aoMudar={aoMudar}
      />
    </div>
  );
}

// opção comprida ("Rescisão antecipada do prazo pelo empregador") ganha a linha inteira para não cortar
const OPCAO_LONGA = 34;

function temOpcaoLonga(campo: CampoDoCalculo): boolean {
  return (campo.opcoes ?? []).some((o) => o.rotulo.length > OPCAO_LONGA);
}

type PropsDaPeca = {
  peca: Peca;
  valores: Valores;
  erros: Erros;
  aoMudar: (chave: string, v: Valor) => void;
};

// um campo do grupo, ou a pena em anos, meses e dias numa linha
export function PecaDoFormulario({ peca, valores, erros, aoMudar }: PropsDaPeca) {
  if (peca.tipo === "pena") {
    return (
      <PenaEmLinha
        campos={peca.campos}
        idDe={(chave) => `calculo-${chave}`}
        valorDe={(chave) => {
          const v = valores[chave];
          return v === undefined || Array.isArray(v) ? "" : v;
        }}
        erroDe={(chave) => erros[chave]}
        aoMudar={aoMudar}
      />
    );
  }
  const c = peca.campo;
  return (
    <CampoDoFormulario
      campo={c}
      valor={valores[c.chave] ?? ""}
      erros={erros}
      aoMudar={(v) => aoMudar(c.chave, v)}
    />
  );
}

type PropsDoItem = Omit<PropsDaPeca, "peca"> & { item: ItemDoGrupo };

// pedido ligado: o campo que liga e, recuados embaixo, os campos do bloco (só os que valem agora)
export function ItemDoFormulario({ item, ...resto }: PropsDoItem) {
  if (item.tipo !== "bloco") return <PecaDoFormulario peca={item} {...resto} />;
  const ligado = item.dentro.length > 0;
  return (
    <div className={cn("space-y-4", ligado && "sm:col-span-2")}>
      <PecaDoFormulario peca={{ tipo: "campo", campo: item.ligador }} {...resto} />
      {ligado && (
        <div className="grid gap-4 border-l-2 border-(--calc-acento) pl-3 sm:ml-1 sm:grid-cols-2 sm:pl-4">
          {item.dentro.map((d) => (
            <ItemDoFormulario key={chaveDoItem(d)} item={d} {...resto} />
          ))}
        </div>
      )}
    </div>
  );
}
