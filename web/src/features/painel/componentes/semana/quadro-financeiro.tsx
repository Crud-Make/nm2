import { dinheiro } from "../../formatacao";
import type { PainelDaSemana } from "../../api/semana";
import { plural } from "./formato";
import { AreaDaSemana } from "./graficos";
import { Contagem, Numero, Quadro } from "./pecas";

type Dados = PainelDaSemana["financeiro"];

function Comprovantes({ dados }: { dados: Dados }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-3">
      <div>
        <Numero valor={dados.comprovantes} className="block text-4xl leading-none" />
        <span className="semana-suave text-xs">
          {dados.comprovantes === 1 ? "comprovante recebido" : "comprovantes recebidos"}
          {dados.comprovantesCentavos !== undefined && (
            <>
              {" · "}
              <Numero
                valor={dados.comprovantesCentavos}
                formatar={dinheiro}
                className="font-medium"
              />
            </>
          )}
        </span>
      </div>
      <p className="semana-suave text-xs tabular-nums">
        {plural(dados.confirmados, "confirmado", "confirmados")} ·{" "}
        <span className={dados.aConfirmar > 0 ? "semana-atencao font-medium" : undefined}>
          {dados.aConfirmar} a confirmar
        </span>
      </p>
    </div>
  );
}

export function QuadroFinanceiro({
  dados,
  dias,
  hoje,
}: {
  dados: Dados;
  dias: string[];
  hoje: string;
}) {
  return (
    <Quadro
      titulo="Financeiro da semana"
      tom="gelo"
      acao={{ rotulo: "Abrir financeiro", para: "/financeiro" }}
    >
      <Comprovantes dados={dados} />
      {dados.comprovantes === 0 ? (
        <p className="semana-suave text-sm">Nenhum comprovante nesta semana</p>
      ) : (
        <AreaDaSemana valores={dados.comprovantesPorDia} dias={dias} hoje={hoje} />
      )}
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        <Contagem rotulo="clientes a pagar" valor={dados.clientesAPagar} />
        <Contagem
          rotulo={`de ${dados.parcelasNaSemana} parcelas pagas`}
          valor={dados.parcelasPagas}
        />
        {dados.aReceberCentavos !== undefined && (
          <Contagem rotulo="a receber" valor={dados.aReceberCentavos} formatar={dinheiro} />
        )}
        <Contagem rotulo="parcelas atrasadas" valor={dados.atrasadas} alerta="erro" />
      </div>
    </Quadro>
  );
}
