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

// caixa: o grupo é de pedidos (algum liga um bloco); toda marca dele vira uma caixa na linha inteira
type PropsDoItem = Omit<PropsDaPeca, "peca"> & { item: ItemDoGrupo; caixa?: boolean };

const CAIXA = "rounded-md border bg-card px-3 py-2.5 sm:col-span-2";
const CAIXA_LIGADA = "border-(--calc-acento)/40 bg-(--calc-gelo)";

// pedido ligado: a caixa do pedido na linha inteira e, quando marcado, os campos dele logo abaixo
export function ItemDoFormulario({ item, caixa = false, ...resto }: PropsDoItem) {
  if (item.tipo !== "bloco") {
    const marca = caixa && item.tipo === "campo" && item.campo.tipo === "booleano";
    const peca = <PecaDoFormulario peca={item} {...resto} />;
    return marca ? <div className={CAIXA}>{peca}</div> : peca;
  }
  const ligado = item.dentro.length > 0;
  return (
    <div className={cn(CAIXA, ligado && CAIXA_LIGADA)}>
      <PecaDoFormulario peca={{ tipo: "campo", campo: item.ligador }} {...resto} />
      {ligado && (
        <div className="mt-3 grid gap-x-4 gap-y-3.5 border-t pt-3 sm:grid-cols-2">
          {item.dentro.map((d) => (
            <ItemDoFormulario key={chaveDoItem(d)} item={d} {...resto} />
          ))}
        </div>
      )}
    </div>
  );
}
