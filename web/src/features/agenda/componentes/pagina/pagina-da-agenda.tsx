import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEventos, type Evento } from "../../api/eventos";
import { FormularioDeEvento } from "../evento";
import { BarraDeControles, type Filtros } from "./barra-de-controles";
import { andar, intervalo, type Visao } from "./datas";
import { FaixaDeNumeros } from "./faixa-de-numeros";
import { VisaoLista } from "./visao-lista";
import { VisaoMes } from "./visao-mes";
import { VisaoSemana } from "./visao-semana";

type Formulario = { evento?: Evento; inicioSugerido?: Date } | null;

export function PaginaDaAgenda({
  admin,
  euId,
}: {
  admin: boolean;
  euId: string;
}) {
  const [visao, setVisao] = useState<Visao>("semana");
  const [data, setData] = useState(() => new Date());
  const [filtros, setFiltros] = useState<Filtros>({});
  const [formulario, setFormulario] = useState<Formulario>(null);
  const { de, ate } = intervalo(visao, data);
  const eventos = useEventos({ de, ate, ...filtros });

  const abrirEvento = (evento: Evento) => setFormulario({ evento });
  const criar = (inicioSugerido: Date) => setFormulario({ inicioSugerido });

  return (
    <div className="flex h-full min-h-[34rem] min-w-0 flex-col gap-2 px-4 pt-3 pb-4">
      <div className="flex flex-wrap items-start gap-x-4 gap-y-2">
        <h1 className="text-xl leading-8 font-semibold">Agenda</h1>
        <div className="min-w-0 flex-1">
          <BarraDeControles
            visao={visao}
            data={data}
            filtros={filtros}
            aoMudarVisao={setVisao}
            aoAndar={(s) => setData((d) => andar(visao, d, s))}
            aoHoje={() => setData(new Date())}
            aoFiltrar={setFiltros}
            aoNovo={() => criar(new Date())}
            admin={admin}
            euId={euId}
          />
        </div>
      </div>
      <FaixaDeNumeros />
      <div className="min-h-0 flex-1 overflow-y-auto">
        {eventos.isPending ? (
          <Carregando rotulo="Carregando a agenda">
            <Esqueleto className="h-full min-h-96" />
          </Carregando>
        ) : eventos.isError ? (
          <EstadoErro
            mensagem="Não foi possível carregar a agenda"
            aoTentar={() => void eventos.refetch()}
          />
        ) : visao === "semana" ? (
          <VisaoSemana
            inicio={de}
            eventos={eventos.data}
            aoAbrir={abrirEvento}
            aoCriar={criar}
          />
        ) : visao === "mes" ? (
          <VisaoMes
            data={data}
            eventos={eventos.data}
            aoAbrir={abrirEvento}
            aoCriar={criar}
          />
        ) : eventos.data.length === 0 ? (
          <EstadoVazio titulo="Nada marcado neste período">
            <Button
              variante="contorno"
              className="mt-2 h-8"
              onClick={() => criar(new Date())}
            >
              Novo evento
            </Button>
          </EstadoVazio>
        ) : (
          <VisaoLista eventos={eventos.data} aoAbrir={abrirEvento} />
        )}
      </div>
      <FormularioDeEvento
        aberto={formulario !== null}
        aoFechar={() => setFormulario(null)}
        evento={formulario?.evento}
        inicioSugerido={formulario?.inicioSugerido}
      />
    </div>
  );
}
