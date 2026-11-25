package tips

// cardsES es la base de fichas en castellano, indexada por el alias de Riot en
// minusculas.
//
// Hoy estan **los 173 campeones**, verificados contra la descripcion de las
// habilidades que da el cliente y no de memoria. El programa igual funciona con
// lo que haya: sin ficha no hay tip, y no mostrar nada es un estado aceptable.
// Eso sigue valiendo para los campeones nuevos, que entran sin ficha hasta que
// alguien se la escriba.
//
// Al agregar una ficha, tres reglas:
//
//  1. Que diga que hacer, no que hace la habilidad.
//  2. Que sea cierto en varios parches. Un tip que depende del balance de la
//     semana envejece mal.
//  3. Que este tambien en cards_en.go, con la misma relacion. Hay un test que
//     lo verifica.
//
// El texto va en castellano correcto, con acentos y enies: estos textos
// terminan en una UI y en prompts de LLM. El que degrada a ASCII es quien
// imprime en la consola de Windows, no el dato.
var cardsES = map[string][]Threat{
	"nami": {
		{Text: "Su burbuja es lenta y se esquiva caminando de costado: es lo único que la deja matarte, lo demás es curar."},
		{On: []Relation{RelPartner, RelLane}, Text: "Su E hace que el aliado al que toca te ralentice con cada golpe: el peligro es el que tiene al lado, no ella."},
	},
	"senna": {
		{Text: "Su W inmoviliza y viaja lejísimos: si te agarra parado, atrás viene todo el daño del equipo."},
		{Text: "Su E los vuelve difíciles de ver a ella y a los que estén cerca: si desaparecen de bot, mirá el mapa antes de empujar."},
	},
	"braum": {
		{Text: "Su E intercepta los proyectiles y los destruye: con el escudo levantado, tirarle habilidades de lejos es regalarlas."},
		{On: []Relation{RelPartner, RelLane}, Text: "Sus golpes acumulan una marca y al completarse te aturden: después de dos, salí de su alcance."},
	},
	"alistar": {
		{Text: "Su combo es W y Q casi al mismo tiempo: te empuja y te lanza por el aire. Si lo tenés al lado, ya estás en rango."},
		{Text: "Su definitiva le saca todo el control de masas y le baja el daño que recibe: con eso prendido, matarlo no es la opción."},
	},
	"viego": {
		{Text: "Si mata a alguien se mete en su cuerpo y usa sus habilidades: que caiga uno de los tuyos en la pelea lo hace más fuerte."},
		{Text: "Su aturdimiento lo tiene que cargar, y cuanto más carga más lejos llega: ese tiempo de carga es tu aviso para moverte."},
	},
	"hecarim": {
		{Text: "Su definitiva termina en una onda que aterroriza, y cuanto más lejos cargó más dura: si viene de lejos, el miedo es largo."},
		{Text: "Cuanta más velocidad tiene, más pega: si lo ves llegar lanzado, no es solo que llega rápido, también pega más fuerte."},
		{Text: "Su E lo deja atravesar unidades y empujarte: meterte entre los minions no lo frena."},
	},
	"jhin": {
		{Text: "Su W inmoviliza si un aliado suyo te pegó hace poco: después de comerte algo del support, el siguiente tiro largo te clava."},
		{Text: "Tiene cuatro balas y después recarga: contá los disparos, porque mientras recarga no se puede defender."},
		{Text: "Su E es una trampa invisible que te frena al pisarla: no entres al pasto sin mirar, sobre todo con poca vida."},
	},
	"soraka": {
		{Text: "Su E te silencia mientras estés adentro y te inmoviliza al terminar: salí de la zona apenas la veas en el piso."},
		{Text: "Cura al equipo entero con la definitiva: para matar a alguien hay que matarla a ella primero o cortarle la curación."},
	},
	"ahri": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Su encanto es lo que la deja matarte: es un proyectil recto y lo tapa cualquier cosa en el medio. Sin eso no tiene con qué entrar."},
		{Text: "Su definitiva son tres saltos seguidos: no la persigas creyendo que se quedó sin escape."},
	},
	"yone": {
		{On: []Relation{RelLane}, Text: "Su E lo devuelve al lugar donde la activó: cuando se separa del cuerpo, la pelea se define ahí y no donde lo ves."},
		{Text: "Su definitiva lo pone detrás del último de la fila y los arrastra a todos: no caminen alineados."},
	},
	"ezreal": {
		{On: []Relation{RelLane, RelPartner}, Text: "Su Q le baja todos los enfriamientos cuando acierta: esquivarla no es solo evitar daño, es dejarlo sin salto."},
		{Text: "Tiene un salto corto casi siempre listo: para matarlo hay que cortarle la salida antes, no perseguirlo después."},
	},
	"kaisa": {
		{Text: "Su definitiva solo salta a alguien marcado, y la W te marca desde larguísimo: si te pegó la W, puede caerte encima desde fuera de la pantalla."},
		{Text: "Las inmovilizaciones de sus aliados también te marcan: si su support te agarra, ella ya tiene el salto habilitado."},
	},
	"lulu": {
		{Text: "Su W te convierte en un animalito y te deja sin ataques ni habilidades: si vas a entrar, contá con que te apaga unos segundos."},
		{Text: "Su definitiva le da vida al que ibas a matar y te empuja: ese objetivo aguanta más de lo que muestra la barra."},
	},
	"jax": {
		{On: []Relation{RelLane}, Text: "Su E lo hace esquivar los ataques básicos: pegarle mientras la tiene activa es regalarle el cambio de golpes."},
		{On: []Relation{RelLane, RelJungle}, Text: "Su salto necesita una unidad para llegar: lejos de los minions y sin nada en el pasto, no tiene cómo entrar."},
	},
	"aatrox": {
		{Text: "Su Q lanza por el aire solo si te pega con la punta: pegado a él, el mismo golpe no te levanta."},
		{Text: "Su W te tira de vuelta si no salís de la zona marcada: cuando te enganche, lo primero es caminar afuera."},
		{Text: "Se cura pegándole a campeones: cambiar golpes largos con él es curarlo, y el corte de curación es lo que lo frena."},
	},
	"masteryi": {
		{Text: "Su Q lo vuelve intocable mientras viaja: guardá el aturdimiento para cuando aterrice, no para cuando salta."},
		{Text: "Su definitiva lo hace inmune a las ralentizaciones: frenarlo con lentitud no sirve, hace falta inmovilizarlo."},
	},
	"blitzcrank": {
		{On: bot, Text: "No te pares a campo abierto: su gancho es el inicio de casi todas sus muertes. Tené minions o pared entre los dos."},
		{On: bot, Text: "Si te engancha ya estás en rango de su combo completo: no pelees ese 2v2, alejate."},
	},
	"thresh": {
		{On: bot, Text: "Su gancho se esquiva de costado, pero ojo con lo que sigue: te empuja de vuelta hacia él."},
		{On: bot, Text: "Su linterna le deja salvar al ADC de un dive: no cantes la muerte hasta que esté lejos."},
	},
	"leona": {
		{Text: "Su todo o nada arranca con el aturdimiento. Desde el nivel 2 es el momento más peligroso del carril."},
		{Text: "Su definitiva aturde solo en el centro: en el borde apenas ralentiza, así que un paso afuera cambia la pelea."},
		{Text: "Su E la trae hasta vos y te inmoviliza: estar lejos no alcanza una vez que la tiró."},
	},
	"nautilus": {
		{On: bot, Text: "Su gancho lo bloquea cualquier cosa, hasta un minion: no lo esquives, tapalo."},
	},
	"pyke": {
		{Text: "Su ultimate ejecuta: con poca vida no estás en peligro, estás muerto. Volvé antes de lo que te parece."},
		{Text: "Su E deja un fantasma que vuelve hacia él y aturde: el peligro no es el desplazamiento, es lo que vuelve."},
		{Text: "Es un support que camina por el río: si desaparece del carril, no está farmeando."},
	},
	"rakan": {
		{On: bot, Text: "Su inicio es a distancia y vuelve solo: aunque lo alejes, no quedó expuesto."},
	},
	"morgana": {
		{Text: "Su definitiva te encadena y, si no te alejás a tiempo, aturde a todos los que sigan atados: romper la cadena es caminar lejos."},
		{Text: "Su Q inmoviliza larguísimo y es un proyectil recto: con eso encima, el resto del combo es gratis."},
		{Text: "Su escudo bloquea el próximo CC: no gastes tu habilidad clave justo contra él."},
	},
	"lux": {
		{On: bot, Text: "Si su primera habilidad te agarra, viene el combo entero: no camines en línea recta."},
	},

	"leesin": {
		{On: []Relation{RelJungle}, Text: "Puede gankear desde el nivel 3 y pasa paredes: cuidá los costados del carril temprano."},
		{On: []Relation{RelJungle}, Text: "Si su primer tiro falla pierde casi todo el combo. Moverse de costado es toda la diferencia."},
	},
	"evelynn": {
		{On: []Relation{RelJungle}, Text: "Desde el nivel 6 es invisible hasta estar encima. Ward de control y no caminar sola."},
	},
	"amumu": {
		{On: []Relation{RelJungle}, Text: "Su inicio es a distancia y lo trae hasta vos: pegado a una pared se lo hacés más fácil."},
	},
	"warwick": {
		{Text: "Su definitiva te suprime varios segundos mientras te pega y se cura con eso: no podés responder nada hasta que termine."},
		{Text: "Su E termina en un aullido que aterroriza: si lo ves aguantando golpes sin hacer nada, lo que viene es el miedo."},
		{Text: "Te detecta con poca vida y corre más rápido hacia vos: con la barra baja no estás a salvo ni lejos."},
	},

	"caitlyn": {
		{On: bot, Text: "Tiene el rango más largo del carril: de frente no vas a ganar un cambio de golpes."},
		{On: bot, Text: "Cuidá dónde pisás: sobre una de sus trampas, el combo que sigue duele mucho más."},
	},
	"draven": {
		{On: bot, Text: "Es muy fuerte temprano, sobre todo en niveles 2 y 3. Jugalo seguro hasta pasar eso."},
		{On: bot, Text: "Si no junta sus hachas pierde la mitad del daño: pelealo cuando tenga que moverse mal para agarrarlas."},
	},
	"jinx": {
		{Text: "Su definitiva cruza media pantalla y pega más cuanta menos vida te queda: con la barra baja no estás a salvo por estar lejos."},
		{Text: "Sus trampas del piso te inmovilizan al pisarlas: en una pelea cerca de ella, mirá dónde caminás."},
		{Text: "Con una muerte cerca se acelera y no para: no pelees a su lado justo cuando acaba de matar a alguien."},
	},
	"ashe": {
		{On: bot, Text: "Su ultimate aturde desde fuera de pantalla y es el inicio de un gank: no te quedes quieto con poca vida."},
	},
	"twitch": {
		{On: bot, Text: "Se vuelve invisible para acercarse: un ward de control en el lugar obvio le arruina el plan."},
	},

	"darius": {
		{Text: "Su definitiva pega más por cada carga de sangrado que tengas encima, y si mata se repite: con cinco cargas te ejecuta desde mucha más vida de la que creés."},
		{Text: "Su Q hace el daño grande con el filo: pegado a él, el mango pega mucho menos y encima no te suma sangrado."},
		{Text: "Su tirón te lleva hacia él: si te agarra, ya estás en rango de todo lo que tiene."},
	},
	"garen": {
		{Text: "Su primer golpe silencia: si te toca, no vas a poder usar nada por unos segundos."},
		{Text: "Su Q le saca las ralentizaciones de encima y lo acelera: frenarlo para escapar no sirve, la usa justo para eso."},
		{Text: "Su ultimate ejecuta con poca vida: no te quedes en el carril pensando que no te alcanza."},
	},
	"malphite": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Desde el nivel 6 su ultimate inicia peleas sin aviso: no se agrupen en línea."},
		{On: []Relation{RelLane, RelJungle}, Text: "Su ultimate ES la pelea, no el inicio de un combo: si la esquivás o la gasta en uno solo, se queda sin nada."},
		{On: []Relation{RelLane}, Text: "Su Q le roba tu velocidad: después de comerla no escapás caminando. Peleá antes de que te la tire, o cuando esté en enfriamiento."},
	},
	"renekton": {
		{On: []Relation{RelLane}, Text: "Su aturdimiento es la W, y con la barra de furia llena pega mucho más: con furia alta no cambies golpes, esperá a que la gaste."},
		{On: []Relation{RelLane}, Text: "Entra y sale con la E, que son dos mitades: si usó la primera para entrarte, se quedó sin la de salir. Esa es tu ventana."},
	},
	"shaco": {
		{Text: "Sus cajas no te matan: te hacen huir. El miedo es lo que lo deja matarte, así que entrar sin visión y con poca vida es el error."},
		{Text: "El golpe con el que sale de invisible es crítico garantizado, y pega más por la espalda. No pelees solo ni le des la espalda."},
	},
	"ekko": {
		{Text: "Su W no aturde sola: aturde cuando él entra al círculo. Si ves la zona en el piso, salí antes de que entre, no después."},
		{Text: "Su ultimate lo vuelve intocable y lo devuelve con vida al lugar donde estaba hace unos segundos: si desaparece, no lo persigas."},
	},
	"teemo": {
		{On: []Relation{RelLane}, Text: "Su ciegue te deja sin ataques básicos: si vivís de pegar, ese es el problema y no el daño."},
		{On: []Relation{RelLane, RelLaner}, Text: "Sus hongos son invisibles: un ward de control en el carril te ahorra muertes."},
	},
	"chogath": {
		{On: []Relation{RelLane}, Text: "Su ultimate ejecuta y no lo frena un escudo: con poca vida no te acerques, aunque le ganes el 1v1."},
	},

	"zed": {
		{Text: "Su definitiva te marca y unos segundos después repite una parte de todo lo que te pegó: esa espera es para salir o escudarte, no para pelear."},
		{Text: "El nivel 6 es el salto: su ultimate más el combo mata de una. Cuidate cuando no sepas dónde está."},
	},
	"yasuo": {
		{Text: "Su definitiva solo se puede tirar sobre alguien que esté en el aire: si nadie lo levanta, no la tiene."},
		{Text: "Su Q a la tercera lanza un torbellino a distancia que levanta: cuando lo veas con las dos cargas, no te pares en línea."},
		{Text: "Su muro bloquea todo lo que vuela: no tires habilidades a distancia contra el muro."},
	},
	"veigar": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Su jaula aturde solo en el borde: si quedás adentro, salir por el lado equivocado es la muerte."},
	},
	"annie": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Cada cuatro habilidades su próximo golpe aturde: mirá ese contador antes de acercarte."},
	},
	"katarina": {
		{Text: "Su definitiva es un canal: cualquier aturdimiento o inmovilización la corta. Esa es la ventana donde se define la pelea."},
		{Text: "Salta a sus dagas: la daga que ves en el piso es por dónde va a entrar, no donde está ella ahora."},
		{Text: "Se cura con cada muerte cercana: no peleen alrededor de ella en grupo si está viva."},
	},
	"monkeyking": {
		{On: []Relation{RelLane}, Text: "Deja un clon para engañarte: si parece que se queda quieto, probablemente no sea él."},
	},

	// Mid: los que te matan de una sin que entiendas de dónde salió.
	"fizz": {
		{Text: "Su E lo deja colgado de la lanza y ahí no se lo puede tocar: lo que le tires en ese momento se pierde. Esperá a que baje."},
		{Text: "Su ultimate es un pez que se te pega y después sale el tiburón: cuando te marca, moverte no alcanza, hay que alejarse de los tuyos."},
	},
	"akali": {
		{Text: "Dentro de su humo no se la puede seleccionar: lo dirigido no le entra, lo de área sí. Tirá al humo, no a ella."},
		{Text: "Su ultimate son dos saltos: el primero solo empuja, el segundo es el que ejecuta. Si sobreviviste al primero, todavía falta el peor."},
	},
	"talon": {
		{Text: "Su E salta paredes: no hay escape por el río ni por el pasto, y vuelve por el lado que no estás mirando."},
		{On: []Relation{RelLane, RelRoamer}, Text: "A la tercera habilidad suya el siguiente golpe te desangra, y ese es el daño grande: contá hasta dos y salí."},
	},
	"syndra": {
		{Text: "Su E aturde solo si hay una esfera en el medio: fijate dónde quedaron en el piso y pasá lejos de ahí."},
		{Text: "Su ultimate te tira todas las esferas juntas: cuantas más haya puestas, más duele. Con el piso lleno, no le cambies golpes."},
	},
	"orianna": {
		{Text: "La pelota no está siempre con ella: todo su daño sale de donde quedó la pelota, así que mirá la pelota y no a Orianna."},
		{Text: "Su ultimate arrastra a todos hacia la pelota: si se la pegó al que entra primero, el que termina agrupado sos vos."},
	},
	"sylas": {
		{Text: "Su ultimate le roba la definitiva de uno de ustedes: la mejor ultimate de tu equipo también es suya, contá con eso antes de pelear."},
		{Text: "Su W lo cura cada vez que pega: alargar la pelea lo deja más sano que al principio, no más débil."},
	},
	"twistedfate": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Su W son tres cartas y la amarilla aturde: el color se ve antes del golpe, así sabés si acercarte o no."},
		{Text: "Desde el nivel 6 su ultimate los revela a todos y lo teletransporta: cuando lo pierdas del mapa, el que muere es el que anda solo."},
	},
	"malzahar": {
		{Text: "Su ultimate te suprime: no te podés mover, ni usar objetos, ni destello. Solo se corta con limpieza o matándolo a él."},
		{Text: "Su pasiva es un escudo que lo hace inmune al control si no recibió daño hace poco: engancharlo de entrada no funciona, primero hay que romperlo."},
	},

	// Jungla: los que aparecen cuando no los estás mirando.
	"khazix": {
		{Text: "Pega mucho más fuerte contra el que está aislado: andar separado de los tuyos es lo que lo invita, no la poca vida."},
		{Text: "Su definitiva lo vuelve invisible varias veces en la misma pelea, no una: un ward de control vale más que un objeto de daño."},
	},
	"vi": {
		{Text: "Su Q se carga antes de salir y cuanto más la carga, más lejos llega: ese momento de carga es tu aviso, y cualquier minion en el medio la frena."},
		{Text: "Su definitiva no se esquiva ni se bloquea: te sigue hasta alcanzarte. Lo único que sirve es no estar a su alcance cuando la tira."},
	},
	"nocturne": {
		{Text: "Su E te aterroriza si no te alejás antes de que termine: apenas te la pega, lo primero es correr, no pelear."},
		{Text: "Su definitiva les apaga la pantalla a todos y después salta sobre uno: cuando se oscurece, juntate con los tuyos antes de que caiga."},
	},
	"rengar": {
		{Text: "Desde el pasto te salta encima con el ataque básico: cualquier maleza sin ward de su lado del mapa es una emboscada esperándote."},
		{Text: "Su definitiva lo camufla y te marca a vos: si ves el aviso de que te está cazando, dejá de andar solo hasta que se le acabe."},
	},
	"kayn": {
		{Text: "Su E lo deja caminar por adentro de las paredes: no hay ruta de escape segura, y el gank entra por donde no hay entrada."},
		{Text: "Su definitiva lo mete adentro tuyo y lo vuelve intocable unos segundos: ese tiempo es para que llegue ayuda, porque al salir pega todo junto."},
	},
	"graves": {
		{Text: "Tiene munición limitada y recarga entre tanda y tanda: el momento de entrarle es cuando lo ves recargando, no cuando te dispara."},
		{Text: "Su humo te deja sin visión adentro: si quedás en la nube, no lo ves aunque esté al lado. Salí de la nube antes de pelear."},
	},
	"jarvaniv": {
		{Text: "Su combo es la bandera y después la Q: si ves la bandera en el piso, lo que viene es él volando hasta ahí. Alejate de la bandera."},
		{Text: "Su definitiva levanta paredes alrededor tuyo: de ahí se sale con destello o un dash, caminando no."},
	},
	"nunu": {
		{Text: "Su bola de nieve crece y acelera mientras rueda, y te tira por el aire: si lo ves agarrar velocidad de lejos, movete ya."},
		{Text: "Su definitiva es un canal largo y todo el daño llega al final: tenés todo ese tiempo para salir del círculo o para interrumpirlo."},
	},

	// Top: los duelistas, donde una decisión mala cuesta el carril entero.
	"fiora": {
		{Text: "Su W bloquea todo mientras dura, y si bloquea un aturdimiento te aturde a vos: cuando la ves levantar la espada, guardate la habilidad importante."},
		{Text: "Su definitiva le marca cuatro puntos alrededor tuyo: quedarte quieto se los regala. Moverse y girar es lo único que la frena."},
	},
	"camille": {
		{Text: "Su E rebota en una pared y te tira por el aire: pegada a las paredes es cuando más fuerte es, a campo abierto no tiene cómo entrar."},
		{Text: "Su definitiva te encierra a solas con ella y de ahí no se sale ni caminando ni con destello: lo que te salva es que lleguen los tuyos."},
	},
	"irelia": {
		{On: []Relation{RelLane, RelLaner}, Text: "Su Q se reinicia con cada cosa que mata: con la ola de minions baja llega hasta vos encadenando saltos. No la dejes con minions heridos cerca."},
		{Text: "Su E son dos cuchillas y el aturdimiento está donde se cruzan, no donde las tira: salí del medio, no de la línea."},
	},
	"mordekaiser": {
		{Text: "Su definitiva te lleva a un 1v1 aparte y le roba parte de tus estadísticas mientras dura: ahí adentro sos más débil y nadie te puede ayudar."},
		{Text: "Su E te arrastra hacia él: estar lejos del grupo no alcanza si seguís dentro del rango."},
	},
	"sett": {
		{Text: "Su W devuelve el daño que le hiciste: cuanto más le pegaste, más fuerte pega él. Después de un cambio largo, salí del cono."},
		{Text: "Su E los junta a los dos que tenga a los costados y ahí sí aturde: si están todos de un lado solo los ralentiza. No lo rodeen."},
	},
	"riven": {
		{Text: "Su Q son tres golpes y el tercero empuja: después de ese tercero le queda un hueco, y ese es el momento de responder."},
		{Text: "Su definitiva le agranda la espada y le suma un corte a distancia: con el arma prendida su alcance ya no es el que venías midiendo."},
	},
	"nasus": {
		{On: []Relation{RelLane, RelLaner}, Text: "Su Q se hace más fuerte con cada minion que remata con ella y eso no se revierte: negarle minions temprano vale más que matarlo."},
		{Text: "Su W te deja casi sin velocidad de ataque ni de movimiento: con eso encima no se huye caminando, hay que tener destello o un dash listo."},
	},
	"tryndamere": {
		{Text: "Su definitiva lo deja sin poder morir unos segundos: pegarle ahí es tiempo perdido. Lo que sirve es alejarse o frenarlo hasta que se le pase."},
		{Text: "Su barra de furia es su probabilidad de crítico: llena, cada golpe pega el doble. Mirá la barra antes de cambiarle golpes."},
	},

	// Bot y support: el 2v2 donde se decide la media hora siguiente.
	"missfortune": {
		{On: []Relation{RelLane, RelPartner}, Text: "Su Q pega al que está adelante y después al que tenga detrás: no te pares en línea atrás de un minion ni de tu support."},
		{Text: "Su definitiva es un canal en cono: cualquier control de masas la corta, y salir de costado también. Correr para atrás es lo único que no sirve."},
	},
	"lucian": {
		{Text: "Cada habilidad que usa le potencia el ataque siguiente a dos disparos: el daño está en los golpes de entre medio, no en el combo."},
		{On: []Relation{RelLane, RelPartner}, Text: "Si su support te inmoviliza se le potencia todo: lo peligroso es el 2v2, él solo no tiene con qué matarte."},
	},
	"samira": {
		{Text: "Su W destruye los proyectiles a su alrededor: tirarle habilidades de lejos mientras gira la espada es regalarlas."},
		{Text: "Su definitiva necesita el combo al máximo y estar encima tuyo: no la dejes encadenar golpes, y si ya la prendió, salí del círculo."},
	},
	"xayah": {
		{Text: "Las plumas que quedan en el piso son el peligro: su E las llama de vuelta e inmoviliza a quien esté en el camino. No camines por donde tiró todo."},
		{Text: "Su definitiva la levanta y la vuelve imposible de atacar unos instantes: lo que le tires ahí se pierde."},
	},
	"tristana": {
		{On: []Relation{RelLane, RelPartner}, Text: "Su alcance crece con cada nivel: la distancia donde estabas seguro deja de serlo sola, sin que ella haga nada."},
		{Text: "Su combo es salto, bomba y empujón, y la bomba explota sola a los pocos segundos: si te la puso, alejate de los tuyos."},
	},
	"janna": {
		{Text: "Su definitiva empuja a todos hacia afuera y cura: deshace el inicio de tu equipo. Entren con alguien que la pueda interrumpir."},
		{Text: "Su Q se carga guardada: cuanto más la tiene, más lejos llega y más alto te tira. Si la ves cargando, no le camines de frente."},
	},
	"zyra": {
		{Text: "Las semillas en el piso son el aviso: una habilidad suya cerca de una semilla la convierte en planta. Pisarlas las mata."},
		{Text: "Su definitiva primero empuja y recién al final los tira por el aire: entre una cosa y la otra hay unos segundos para salir."},
	},
	"bard": {
		{Text: "Su Q aturde solo si te empuja contra una pared o contra otro de los tuyos: parado a campo abierto, solo te ralentiza."},
		{Text: "Su definitiva congela todo lo que toca, también a los tuyos: si cae sobre tu equipo no es para salvarte. Salí del círculo o esperá a que pase."},
	},

	// Septima tanda: los que tienen una regla propia que nadie te explica.
	"olaf": {
		{Text: "Su definitiva lo vuelve inmune al control de masas: con eso prendido, aturdirlo o frenarlo no existe. O corrés o le ganás a los golpes."},
		{Text: "Cuanta menos vida le queda, más rápido pega y más se cura: dejarlo bajo y seguir peleando es como se pierde el cambio."},
	},
	"galio": {
		{Text: "Su definitiva lo teletransporta hasta un aliado y cae tirando a todos por el aire: si uno de ellos entra solo y confiado, Galio ya viene en camino."},
		{Text: "Al soltar su W te provoca y te obliga a atacarlo: si estás cerca cuando la suelta, perdés el control unos segundos."},
	},
	"xinzhao": {
		{Text: "Su tercer golpe seguido te tira por el aire: contá dos y salí de su alcance antes del tercero."},
		{Text: "Su definitiva empuja hacia afuera a todos menos al que él marcó: no lo rodeen, los separa del que quiere matar."},
	},
	"urgot": {
		{Text: "Su definitiva te engancha y, si estás con poca vida, te arrastra y te ejecuta: con la barra baja no alcanza con alejarte, hay que salir del alcance antes."},
		{Text: "Su E lo hace cargar y te tira detrás suyo: pararte entre él y tu torre es justo donde no querés estar."},
	},
	"leblanc": {
		{Text: "Cuando baja del 40% de vida deja un clon y se vuelve invisible un segundo: al que le seguís pegando puede no ser ella."},
		{Text: "Su E te encadena y recién inmoviliza segundo y medio después: ese tiempo es para alejarte y cortarla, no para pelear."},
	},
	"vladimir": {
		{Text: "Su W lo hunde en sangre y lo vuelve intocable dos segundos: lo que le tires ahí se pierde, y así esquiva cualquier definitiva."},
		{Text: "Se cura con cada Q, también sobre minions: en carril no se le gana a los golpes, se le gana no dejándolo pegar."},
	},
	"fiddlesticks": {
		{Text: "Su Q aterroriza, y si venía sin ser visto el terror dura más: el pasto sin ward de su lado del mapa es donde empieza la pelea."},
		{Text: "Su baratija es un espantapájaros falso: lo que parece un Fiddlesticks quieto en el pasto puede ser el muñeco."},
	},
	"kayle": {
		{Text: "Su definitiva vuelve invulnerable a un aliado: si la tira sobre el que estabas matando, dejalo y salí, esos segundos no se pelean."},
		{Text: "Gana alcance y daño con cada nivel: el momento de pelearla es temprano, y cada minuto que pasa es peor para vos."},
	},
	"ryze": {
		{Text: "Su W solo inmoviliza si antes te pegó la E: si te cayó el orbe encima, lo que viene es la jaula."},
		{Text: "Su definitiva abre un portal que mueve a todo su equipo: pueden llegar de otro lado del mapa, no cuentes solo a los que ves."},
	},
	"sion": {
		{Text: "Cuando muere revive unos segundos pegando muy rápido: la pelea no termina cuando cae, retrocedé en vez de quedarte a rematar."},
		{Text: "Su Q la carga antes de soltarla y, cargada entera, te tira por el aire: cuanto más tiempo la ves cargando, peor es quedarse parado."},
	},
	"sivir": {
		{Text: "Su E bloquea entera la próxima habilidad que le tires: si la ves con el escudo puesto, no gastes ahí el inicio de la pelea."},
		{Text: "Su definitiva le da velocidad a todo el equipo: cuando la prende, huir caminando deja de ser una opción."},
	},
	"zilean": {
		{Text: "Su definitiva revive a un aliado donde murió: matar al que la tiene puesta no sirve si no podés matarlo dos veces."},
		{Text: "Su bomba se pega y explota tres segundos después: si te la puso, alejate de los tuyos en vez de esperar a ver qué pasa."},
	},
	"singed": {
		{Text: "Su veneno es un rastro que deja al caminar: perseguirlo es correr adentro del veneno. Cortale el paso o dejalo ir."},
		{Text: "Su E te levanta y te tira detrás de él: mientras lo perseguís, eso te deja del lado de su torre y sin salida."},
	},
	"karthus": {
		{Text: "Su definitiva le pega a todo tu equipo esté donde esté: con poca vida no estás a salvo ni volviendo a la base."},
		{Text: "Cuando muere sigue tirando hechizos unos segundos: no se festeja ni se entra a la pelea hasta que el fantasma se apaga."},
	},
	"rammus": {
		{Text: "Su W le devuelve el daño a quien le pega: cuanto más rápido le pegues, más te pega él. Con el caparazón puesto, no es a él a quien hay que pegarle."},
		{Text: "Su E te provoca y te obliga a atacarlo: si estás a su lado cuando la usa, vas a caminar hacia él aunque no quieras."},
	},
	"anivia": {
		{Text: "Cuando la matás se convierte en un huevo: si no rompés el huevo, revive entera. La pelea no terminó."},
		{Text: "Su muro de hielo corta el paso donde ella quiera: antes de entrar a pelearla, mirá por dónde pensabas salir."},
	},

	// Octava tanda: tanques, magos de apoyo y los duelistas raros.
	"drmundo": {
		{Text: "Su pasiva le aguanta el primer control de masas y no le hace nada: si el plan es aturdirlo, el primero se pierde. El que cuenta es el segundo."},
		{Text: "Su definitiva lo cura muchísimo de golpe y le sigue curando: bajarle la vida a la mitad no es tenerlo ganado."},
	},
	"sona": {
		{Text: "Su definitiva aturde a todos los que estén en línea y los pone a bailar: es lo único que la hace peligrosa. No caminen en fila hacia ella."},
		{Text: "No tiene escape de ningún tipo: si la agarrás fuera de posición, no se va a poder ir."},
	},
	"kassadin": {
		{Text: "Su definitiva lo teletransporta cerca y la puede repetir cada pocos segundos: alejarse caminando no funciona, hay que frenarlo."},
		{Text: "Recibe menos daño mágico por su pasiva: si pegás mágico, tu momento es temprano y después deja de serlo."},
	},
	"gangplank": {
		{Text: "Sus barriles encadenan: uno hace explotar al siguiente. Romper el primero que ves corta toda la cadena."},
		{Text: "Su W le saca el control de masas y lo cura: aturdirlo y esperar no alcanza, se lo come de un mordisco."},
	},
	"corki": {
		{Text: "Junta misiles con el tiempo y puede tirar la definitiva varias veces seguidas: su daño a distancia no se le acaba como a otros."},
		{Text: "Su W lo hace volar sobre las paredes y deja fuego atrás: no cuentes la pared como escape."},
	},
	"karma": {
		{Text: "Su W te ata y te inmoviliza si no cortás el enlace a tiempo: lo que lo corta es alejarse, y hay unos segundos para hacerlo."},
		{Text: "Su Mantra potencia la habilidad siguiente: cuando se le prende el aura, la que viene pega o escuda el doble."},
	},
	"taric": {
		{Text: "Su definitiva vuelve invulnerable a todo su equipo, y tarda unos segundos en salir: si ves el brillo dorado, frená el combo y esperá."},
		{Text: "Su E aturde después de una demora corta y se ve venir: el aturdimiento cae donde apunta, no donde está él parado."},
	},
	"trundle": {
		{Text: "Su E levanta un pilar de hielo en medio del camino y lo usa para cortarte la huida: no escapes por un pasillo angosto."},
		{Text: "Su definitiva le roba vida y resistencias al que la recibe: al tanque de tu equipo lo deja blando justo cuando entra."},
	},
	"swain": {
		{Text: "Su E va y vuelve: la ida no hace nada, la vuelta inmoviliza. Si la esquivaste de entrada, todavía falta la mitad."},
		{Text: "Su definitiva lo cura con todos los que tenga cerca: pelearlo rodeado es darle vida. O lo sacan de la pelea o se alejan."},
	},
	"maokai": {
		{Text: "Su W lo vuelve intocable mientras viaja hacia vos y te inmoviliza al llegar: una vez que salió, esquivarla no es una opción."},
		{Text: "Sus retoños en el pasto son visión y daño: entrar a una maleza suya sin limpiarla es avisar que llegaste."},
	},
	"elise": {
		{Text: "Su E en forma humana aturde y es lo que arranca todo: esquivá el capullo y el combo entero se le cae."},
		{Text: "Cambia entre humana y araña: de lejos tira el capullo, de cerca pega según la vida que te falta. Con poca vida, la araña es peor."},
	},
	"brand": {
		{Text: "Su Q solo aturde si ya estás en llamas: la primera habilidad te prende y la segunda te aturde. Salí después de la primera."},
		{Text: "Su definitiva rebota entre los que estén cerca y pega más con cada rebote: separarse es lo que la apaga."},
	},
	"vayne": {
		{Text: "Cada tercer golpe suyo sobre vos pega según tu vida máxima: aguantar dos y quedarte ahí es justo lo que no hay que hacer."},
		{Text: "Su E te empuja y, si chocás contra una pared, te aturde: peleala lejos de las paredes, nunca contra ellas."},
	},
	"rumble": {
		{Text: "Su barra de calor es el aviso: en rojo todo le pega más fuerte, pero después se sobrecalienta y no puede usar nada un rato. Ese rato es tuyo."},
		{Text: "Su definitiva es una línea de fuego larga que corta el paso: no la atravieses, rodeala."},
	},
	"cassiopeia": {
		{Text: "Su W deja nubes en el piso que te dejan sin destello y sin dashes mientras las pisás: mirá el suelo antes de escapar."},
		{Text: "Su definitiva aturde solo a los que la están mirando de frente: darle la espalda y correr te deja ralentizado, no aturdido."},
	},
	"skarner": {
		{Text: "Su definitiva te suprime y te arrastra con él: mientras dura no se puede hacer nada, y te lleva justo adonde están los suyos."},
		{Text: "Su E lo hace embestir atravesando el terreno y te estrella contra la siguiente pared: pegado a una pared es donde más duele."},
	},

	// Novena tanda: los que cambian de forma, de postura o de regla a mitad de partida.
	"heimerdinger": {
		{Text: "Sus torretas son el carril: pelearlo entre las tres es pelear un 4v1. O las rompés primero o esperás a que se le caigan."},
		{Text: "Su E aturde solo si te pega de lleno; de rozada apenas te frena. La granada se esquiva caminando de costado, no para atrás."},
	},
	"nidalee": {
		{Text: "Su jabalina pega más fuerte cuanto más lejos la tira: estar cerca es más seguro que estar lejos, al revés de lo que parece."},
		{Text: "En forma de puma remata al que tiene poca vida: con la barra baja, la distancia no te salva, salta."},
	},
	"udyr": {
		{Text: "Su E aturde en el primer golpe contra cada uno: no es un aturdimiento por pelea, es uno por cabeza."},
		{Text: "Cambia de postura todo el tiempo y cada una hace otra cosa: miralo a él y no a la barra de habilidades para saber qué viene."},
	},
	"poppy": {
		{Text: "Su E te empuja y te aturde si chocás contra una pared: cerca de las paredes su empujón vale el doble."},
		{Text: "Su definitiva es un martillazo cargado que manda lejísimos al que agarra: si la ves cargando, salí de la línea."},
	},
	"gragas": {
		{Text: "Su barril explota cuando él quiere, no al caer: quedarse al lado esperando a ver qué pasa es el error."},
		{Text: "Su E lo hace embestir y aturde a todos los que choca: el combo es barril y después panza, en ese orden."},
	},
	"pantheon": {
		{Text: "Su E lo vuelve invulnerable a todo lo que venga de frente: pegarle de frente con el escudo puesto es tirar el combo a la basura."},
		{Text: "Su W salta y aturde, y es lo que le abre todo lo demás: sin ese aturdimiento encima, su daño se esquiva."},
	},
	"yorick": {
		{Text: "Su W es una jaula de paredes a tu alrededor: se rompe a golpes, pero mientras tanto no salís. Rompela en vez de correr."},
		{Text: "Pelea con muertos invocados: matarlos a ellos primero le saca la mitad del daño."},
	},
	"kennen": {
		{Text: "Cada habilidad suya te deja una marca y a la tercera te aturde: contá dos y salí de su alcance."},
		{Text: "Su definitiva aturde a todos los que tenga cerca mientras dura: cuando entra al grupo, el problema es seguir juntos."},
	},
	"kogmaw": {
		{Text: "Cuando lo matás explota cuatro segundos después: rematarlo y quedarte parado encima es como te morís de más."},
		{Text: "Su W le da muchísimo alcance un rato: cuando se le prende, la distancia que venías midiendo deja de valer."},
	},
	"shen": {
		{Text: "Su definitiva lo teletransporta hasta cualquier aliado y le pone un escudo: el 1v1 que creías ganado deja de serlo sin aviso."},
		{Text: "Su W bloquea los ataques básicos de quien esté en la zona de su espada: adentro de ese círculo, pegar a mano no sirve."},
	},
	"xerath": {
		{Text: "Su definitiva lo deja clavado en el lugar tirando desde lejísimos: mientras canaliza no se mueve, y ese es el momento de entrarle."},
		{Text: "Su W pega más fuerte en el centro: si caíste adentro, salí por el borde más cercano y no por donde entraste."},
	},
	"shyvana": {
		{Text: "Su definitiva la convierte en dragón y empuja a todos los que atraviesa: entra volando desde donde no la estás mirando."},
		{Text: "Acumula defensas con cada cosa grande que mata: cuanto más la dejás farmear tranquila, más difícil es matarla."},
	},
	"volibear": {
		{Text: "Su Q lo acelera hacia vos y aturde al primero que alcanza: correr en línea recta es darle justo lo que quiere."},
		{Text: "Su definitiva apaga las torres cercanas un rato: cuando salta, la torre deja de protegerte."},
	},
	"varus": {
		{Text: "Su definitiva inmoviliza y se contagia a los que estén cerca: si agarra a uno y están juntos, caen todos."},
		{Text: "Su Q se carga: cuanto más la tiene cargada, más lejos llega y más pega. Verlo quieto apuntando es el aviso para moverte."},
	},
	"viktor": {
		{Text: "Su W es un campo que te ralentiza y, si te quedás adentro, te aturde: salir de ahí es más urgente que seguir pegándole."},
		{Text: "Mejora sus habilidades de a una con lo que farmea: la misma habilidad que esquivabas temprano después hace algo distinto."},
	},
	"sejuani": {
		{Text: "Fuera de combate lleva una armadura de escarcha que la hace inmune a las ralentizaciones: primero hay que romperla, y se rompe pegándole."},
		{Text: "Sus golpes te van congelando y su E aturde recién con el contador lleno: ese contador es el tiempo que tenés para alejarte."},
	},

	// Decima tanda: los que pelean con el terreno y con el tiempo.
	"ziggs": {
		{Text: "Sus minas quedan sembradas y te frenan al pisarlas: escapar por donde él ya tiró es como se termina de morir."},
		{Text: "Su definitiva llega desde fuera de la pantalla: con poca vida, quedarse cerca de su carril es regalar la muerte."},
	},
	"jayce": {
		{Text: "Cambia entre martillo y cañón: de lejos te castiga con el cañón y de cerca te empuja con el martillo. El alcance que le medís cambia en un segundo."},
		{Text: "Su portal acelera y potencia el disparo que lo atraviesa: si ves el arco en el piso, lo que pase por ahí pega más."},
	},
	"lissandra": {
		{Text: "Su definitiva se la puede tirar a ella misma: queda intocable y curándose unos segundos. No gastes el combo contra el hielo."},
		{Text: "Su E la teletransporta hasta la garra que lanzó: si ves la garra venir, ella puede aparecer ahí."},
	},
	"diana": {
		{Text: "Su definitiva atrae a todos los que tenga cerca y después explota: estar agrupados cuando salta es lo que la hace fuerte."},
		{Text: "Su E no tiene enfriamiento si antes te marcó con la Q: esquivar la Q es lo que le corta el salto."},
	},
	"quinn": {
		{Text: "Su Q te ciega y te deja sin ataques básicos un rato: si vivís de pegar, ese es el problema y no su daño."},
		{Text: "Su definitiva le da una velocidad enorme por el mapa: aparece en otro carril sin que la veas pasar."},
	},
	"aurelionsol": {
		{Text: "Su E es un agujero negro que te arrastra al centro mientras dura: salí por el borde apenas aparece, después cuesta el doble."},
		{Text: "Cuanto más farmea, más grandes se le hacen las habilidades, y eso no se revierte: dejarlo tranquilo en el carril se paga después."},
	},
	"zoe": {
		{Text: "Su E te duerme, y el primer golpe que recibas dormido pega muchísimo más: si te durmió, lo que viene es todo junto."},
		{Text: "Puede recoger los hechizos de invocador que quedan tirados y usarlos: un destello o una ignición de más pueden salir de la nada."},
	},
	"seraphine": {
		{Text: "Su definitiva encanta a todos los que toca y se alarga con cada uno que alcanza: cuanto más juntos estén, más lejos llega."},
		{Text: "Cada tercera habilidad la lanza dos veces: la misma que venías esquivando a veces viene duplicada."},
	},
	"gnar": {
		{Text: "Su barra de rabia es el aviso: llena se transforma en Mega Gnar y recién ahí tiene el aturdimiento. El momento de pelearlo es cuando está chiquito."},
		{Text: "Su definitiva empuja a todos y aturde a los que choquen contra una pared: no peleen con la espalda contra el muro."},
	},
	"zac": {
		{Text: "Cuando lo matás se parte en cuatro pedazos y revive si se juntan: pisar los pedazos es lo que lo mata de verdad."},
		{Text: "Su E lo estira y lo manda volando desde muy lejos: la pared no es distancia, y el inicio llega desde donde no lo ves."},
	},
	"velkoz": {
		{Text: "Cada tres habilidades suyas te revienta con un golpe grande aparte: contá dos y salí de la línea."},
		{Text: "Su definitiva es un rayo que sigue el cursor varios segundos: cualquier control de masas lo corta, y caminar cruzado lo hace fallar."},
	},
	"taliyah": {
		{Text: "Su W te empuja en la dirección que ella elija: te puede tirar adentro de su equipo, no solamente lejos."},
		{Text: "Su E son minas que aturden si te empujan hasta ellas: el combo es sembrar primero y empujar después."},
	},
	"akshan": {
		{Text: "Su E lo engancha al terreno y lo hace girar disparando: pegado a las paredes es donde mejor pelea, y desde ahí también se va."},
		{Text: "Si mata al que mató a uno de los suyos, lo revive: quedarte con la kill mientras él está cerca puede devolvértela en contra."},
	},
	"belveth": {
		{Text: "Su W te tira por el aire con la cola y es su único control: esquivado eso, lo demás es daño del que se puede caminar."},
		{Text: "Acumula velocidad de ataque para siempre con cada cosa grande que mata: cada minuto que farmea tranquila pega más rápido."},
	},
	"kindred": {
		{Text: "Su definitiva hace que nadie pueda morir adentro del círculo, ni ellos ni ustedes: salí del círculo o esperá a que termine."},
		{Text: "Junta marcas cazando, y cada cacería que completa lo hace más fuerte para siempre: negarle una marca vale más que una muerte."},
	},
	"zeri": {
		{Text: "Su W atraviesa las paredes y se convierte en un láser largo: estar del otro lado de un muro no te cubre."},
		{Text: "Su E le deja cruzar cualquier terreno: no hay pared que la frene, ni cuando entra ni cuando se va."},
	},

	// Undecima tanda: los que se disfrazan, se esconden o pelean desde otro cuerpo.
	"tahmkench": {
		{Text: "Su definitiva se traga a un aliado y lo saca de la pelea: el que estabas por matar desaparece adentro del sapo."},
		{Text: "Cada golpe suyo te va marcando y, con la marca completa, te puede comer a vos: contá los lengüetazos, porque al tercero ya no decidís."},
	},
	"briar": {
		{Text: "Su W la vuelve loca y la manda sola contra el más cercano, sin que ella elija: a veces no te está cazando a vos."},
		{Text: "Su definitiva la lanza en línea recta contra el primero que toca y lo atemoriza: el que va adelante del grupo es el que se la come."},
	},
	"kled": {
		{Text: "Cuando le matan la montura no muere: se baja y sigue peleando, y después puede volver a montar. La primera barra no es la última."},
		{Text: "Su Q es una trampa que engancha y te arrastra hacia él si no te alejás a tiempo: lo que la rompe es caminar lejos, rápido."},
	},
	"qiyana": {
		{Text: "Su arma cambia según el terreno que toca: con el río te frena, con el pasto se esconde, con la roca aturde. Mirá dónde se paró antes de entrar."},
		{Text: "Su definitiva explota contra las paredes y aturde a todo lo que esté cerca: peleándola pegados a un muro, los agarra a todos."},
	},
	"azir": {
		{Text: "Pega con soldados y no con él: el alcance que importa es el del soldado, que puede estar mucho más adelante que Azir."},
		{Text: "Su definitiva es un muro de soldados que empuja a todos hacia atrás: te puede sacar de la pelea o encerrarte contra tu propia torre."},
	},
	"yuumi": {
		{Text: "Pegada a un aliado no se la puede tocar, ni siquiera con habilidades de área: para matarla hay que matar al que la lleva."},
		{Text: "Su Q pega mucho más fuerte cuanto más tiempo vuela: lo que viene de lejísimos es lo que duele, lo de cerca casi no."},
	},
	"illaoi": {
		{Text: "Su E te arranca el espíritu y lo deja parado al lado: todo lo que le peguen a ese espíritu te lo hacen a vos. Salí del área, no le pegues al fantasma."},
		{Text: "Los tentáculos son el daño, no ella: peleala lejos de las paredes, que es donde no tiene dónde ponerlos."},
	},
	"reksai": {
		{Text: "Bajo tierra te detecta aunque no te vea: esconderse en un pasto no sirve contra ella."},
		{Text: "Sus túneles la mueven por la jungla al instante: haberla visto lejos no quiere decir que esté lejos."},
	},
	"ivern": {
		{Text: "Su Q te inmoviliza y además le deja a su equipo saltar hasta vos: no es solo la raíz, es la raíz con todos encima."},
		{Text: "Crea pasto donde no había: un arbusto que apareció de la nada es una emboscada, no decoración."},
	},
	"kalista": {
		{Text: "Sus lanzas se te van clavando y, cuando las arranca, llega todo el daño junto: cuantas más tengas encima, más urgente es salir."},
		{Text: "Su definitiva agarra a su support y lo lanza contra ustedes: el inicio de la pelea no sale de ella, sale del que tiene al lado."},
	},
	"ornn": {
		{Text: "Su definitiva es un elemental enorme que cruza el mapa y arrastra a todo lo que toca: no te quedes parado en la línea por donde viene."},
		{Text: "Su E lo hace embestir y, si choca contra una pared, revienta todo alrededor: pegado a los muros es donde lo tiene a favor."},
	},
	"neeko": {
		{Text: "Puede copiar el aspecto de uno de sus aliados: el que parece su support puede ser Neeko. Si uno de ellos camina raro, miralo dos veces."},
		{Text: "Su definitiva se carga un momento antes de saltar y aturde a todos los de alrededor: ese momento de carga es para alejarse, no para pegarle."},
	},
	"aphelios": {
		{Text: "Cambia de arma todo el tiempo y cada una hace otra cosa: no hay un combo fijo que aprenderse, mirá qué arma tiene en la mano."},
		{Text: "Con el rifle largo castiga desde fuera de tu alcance: cuando te pega de lejísimos no es que te acercaste mal, es el arma."},
	},
	"rell": {
		{Text: "Su W la hace caer con la armadura y tira por el aire a todos los de alrededor: cuando se baja del caballo, eso es el inicio."},
		{Text: "Su definitiva arrastra hacia ella a todos los que tenga cerca: separarse es lo único que la deja sin pelea."},
	},
	"vex": {
		{Text: "Cada tanto se le prende la pasiva y su siguiente habilidad te asusta y te corta el dash: entrar con un salto justo ahí no funciona."},
		{Text: "Su definitiva la marca y la puede volver a tirar si mata: una sola persecución le puede cruzar media pelea."},
	},
	"ambessa": {
		{Text: "Su definitiva salta al más lejano de la línea y lo suprime al caer: el que está atrás creyéndose seguro es justo el objetivo."},
		{Text: "Después de cada habilidad se desplaza un poco: su alcance real es más largo que el círculo que ves."},
	},

	// Duodecima tanda: los nuevos y los que cambian de habilidades a mitad de pelea.
	"mel": {
		{Text: "Su W destruye los proyectiles que le llegan y los contesta con los suyos: tirarle una habilidad de frente a la nova es regalársela."},
		{Text: "Su definitiva golpea a todos los que tengan su marca, estén donde estén: alejarse no la saca. Lo que la saca es matarla a ella."},
	},
	"yunara": {
		{Text: "Su definitiva no hace daño por sí sola: le mejora las habilidades básicas un rato. Cuando se prende, lo que cambia es todo lo demás."},
		{Text: "Su E le da velocidad y la deja atravesar unidades: meterte entre los minions no la frena."},
	},
	"locke": {
		{Text: "Su daño al impacto crece con la vida que te falta: la última parte de tu barra se le va mucho más rápido de lo que parece."},
		{Text: "Su definitiva ejecuta al que está con poca vida: retroceder no alcanza si seguís dentro de su alcance."},
	},
	"lillia": {
		{Text: "Su definitiva duerme a todos los que tengan su polvo encima, y el primer golpe los despierta pegando más fuerte: si te durmió, lo que viene es todo junto."},
		{Text: "Casi todo su daño es prolongado, no de golpe: te seguís muriendo después de que se fue. Volvé a curarte aunque creas que zafaste."},
	},
	"gwen": {
		{Text: "Dentro de su niebla solo la pueden tocar los que estén adentro: desde afuera no le entra nada. O entrás o esperás a que se le acabe."},
		{Text: "Su Q son seis cortes y el centro hace daño verdadero: salir caminando para atrás es lo peor, salí de costado."},
	},
	"renata": {
		{Text: "Su Q te inmoviliza y después te lanza en la dirección que ella elija: te puede tirar adentro de su equipo, no solo lejos."},
		{Text: "Su definitiva enloquece a los tuyos y los hace pegarse entre ellos: cuando pasa la ola, lo único que sirve es separarse."},
	},
	"aurora": {
		{Text: "Su W la hace saltar y quedar invisible unos segundos: si desaparece después de un salto, no se fue lejos, está al lado."},
		{Text: "Su definitiva parte el terreno y deja una zona que ralentiza: pelear ahí adentro es pelear a la mitad de velocidad."},
	},
	"nilah": {
		{Text: "Su W le deja esquivar todos los ataques básicos un rato: si vivís de pegar a mano, ese es justo el momento de no hacerlo."},
		{Text: "Su definitiva gira y arrastra hacia ella a todos los que alcanza: si estaban juntos cuando entra, los junta todavía más."},
	},
	"ksante": {
		{Text: "Su definitiva te manda a través de las paredes y lo deja a él más frágil pero mucho más peligroso: después de eso estás peleando contra otro K'Sante."},
		{Text: "Su W se carga y, cuanto más la carga, más lejos te empuja y te aturde: si lo ves plantado cargando, salí de la línea."},
	},
	"smolder": {
		{Text: "Acumula cargas con cada cosa que remata y su Q se hace cada vez más fuerte: negarle cargas temprano vale más que matarlo una vez."},
		{Text: "Su E lo hace volar sobre el terreno y bombardear al que tenga menos vida: con la barra baja, una pared no te esconde."},
	},
	"milio": {
		{Text: "Su definitiva les saca el control de masas a todos y los cura: si tu inicio depende de un aturdimiento, se lo limpia entero."},
		{Text: "Pone una zona que cura y encima le da más alcance a los que estén adentro: sacarlos de esa zona rinde más que pegarle a él."},
	},
	"zaahen": {
		{Text: "Su W es una estocada que te arrastra hacia él: la distancia que creías segura no lo es si quedaste en la línea."},
		{Text: "Acumula daño con cada golpe que te mete: cuanto más larga es la pelea, más fuerte se pone. Cortar el cambio temprano es lo que sirve."},
	},
	"hwei": {
		{Text: "Tiene tres juegos de habilidades distintos y elige cuál usar: no hay un combo fijo que aprenderse, mirá qué símbolo se le prende antes."},
		{Text: "Su definitiva agarra al primero que toca y la zona se expande desde ahí: si están juntos, el daño les llega a todos."},
	},
	"naafiri": {
		{Text: "Pelea con una jauría: el daño no sale solo de ella, y matar a los perros le saca la mitad."},
		{Text: "Su W la vuelve intocable un momento y le suma perros: lo que le tires justo ahí se pierde."},
	},
}
