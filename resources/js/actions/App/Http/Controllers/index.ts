import GameController from './GameController'
import RulesController from './RulesController'
import Settings from './Settings'

const Controllers = {
    RulesController: Object.assign(RulesController, RulesController),
    GameController: Object.assign(GameController, GameController),
    Settings: Object.assign(Settings, Settings),
}

export default Controllers