import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition, applyUrlDefaults } from './../../wayfinder'
/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
export const index = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

index.definition = {
    methods: ["get","head"],
    url: '/games',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
index.url = (options?: RouteQueryOptions) => {
    return index.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
index.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
index.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: index.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
const indexForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
indexForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::index
* @see app/Http/Controllers/GameController.php:22
* @route '/games'
*/
indexForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: index.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

index.form = indexForm

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
export const create = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

create.definition = {
    methods: ["get","head"],
    url: '/games/create',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
create.url = (options?: RouteQueryOptions) => {
    return create.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
create.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
create.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: create.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
const createForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
createForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::create
* @see app/Http/Controllers/GameController.php:34
* @route '/games/create'
*/
createForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: create.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

create.form = createForm

/**
* @see \App\Http\Controllers\GameController::store
* @see app/Http/Controllers/GameController.php:42
* @route '/games'
*/
export const store = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

store.definition = {
    methods: ["post"],
    url: '/games',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\GameController::store
* @see app/Http/Controllers/GameController.php:42
* @route '/games'
*/
store.url = (options?: RouteQueryOptions) => {
    return store.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\GameController::store
* @see app/Http/Controllers/GameController.php:42
* @route '/games'
*/
store.post = (options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\GameController::store
* @see app/Http/Controllers/GameController.php:42
* @route '/games'
*/
const storeForm = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\GameController::store
* @see app/Http/Controllers/GameController.php:42
* @route '/games'
*/
storeForm.post = (options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: store.url(options),
    method: 'post',
})

store.form = storeForm

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
export const show = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

show.definition = {
    methods: ["get","head"],
    url: '/games/{game}',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
show.url = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { game: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { game: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            game: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        game: typeof args.game === 'object'
        ? args.game.id
        : args.game,
    }

    return show.definition.url
            .replace('{game}', parsedArgs.game.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
show.get = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
show.head = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: show.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
const showForm = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
showForm.get = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::show
* @see app/Http/Controllers/GameController.php:52
* @route '/games/{game}'
*/
showForm.head = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: show.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

show.form = showForm

/**
* @see \App\Http\Controllers\GameController::start
* @see app/Http/Controllers/GameController.php:62
* @route '/games/{game}/start'
*/
export const start = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: start.url(args, options),
    method: 'post',
})

start.definition = {
    methods: ["post"],
    url: '/games/{game}/start',
} satisfies RouteDefinition<["post"]>

/**
* @see \App\Http\Controllers\GameController::start
* @see app/Http/Controllers/GameController.php:62
* @route '/games/{game}/start'
*/
start.url = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { game: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { game: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            game: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        game: typeof args.game === 'object'
        ? args.game.id
        : args.game,
    }

    return start.definition.url
            .replace('{game}', parsedArgs.game.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\GameController::start
* @see app/Http/Controllers/GameController.php:62
* @route '/games/{game}/start'
*/
start.post = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'post'> => ({
    url: start.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\GameController::start
* @see app/Http/Controllers/GameController.php:62
* @route '/games/{game}/start'
*/
const startForm = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: start.url(args, options),
    method: 'post',
})

/**
* @see \App\Http\Controllers\GameController::start
* @see app/Http/Controllers/GameController.php:62
* @route '/games/{game}/start'
*/
startForm.post = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'post'> => ({
    action: start.url(args, options),
    method: 'post',
})

start.form = startForm

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
export const state = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: state.url(args, options),
    method: 'get',
})

state.definition = {
    methods: ["get","head"],
    url: '/api/games/{game}/state',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
state.url = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions) => {
    if (typeof args === 'string' || typeof args === 'number') {
        args = { game: args }
    }

    if (typeof args === 'object' && !Array.isArray(args) && 'id' in args) {
        args = { game: args.id }
    }

    if (Array.isArray(args)) {
        args = {
            game: args[0],
        }
    }

    args = applyUrlDefaults(args)

    const parsedArgs = {
        game: typeof args.game === 'object'
        ? args.game.id
        : args.game,
    }

    return state.definition.url
            .replace('{game}', parsedArgs.game.toString())
            .replace(/\/+$/, '') + queryParams(options)
}

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
state.get = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: state.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
state.head = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: state.url(args, options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
const stateForm = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: state.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
stateForm.get = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: state.url(args, options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\GameController::state
* @see app/Http/Controllers/GameController.php:75
* @route '/api/games/{game}/state'
*/
stateForm.head = (args: { game: string | { id: string } } | [game: string | { id: string } ] | string | { id: string }, options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: state.url(args, {
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

state.form = stateForm

const games = {
    index: Object.assign(index, index),
    create: Object.assign(create, create),
    store: Object.assign(store, store),
    show: Object.assign(show, show),
    start: Object.assign(start, start),
    state: Object.assign(state, state),
}

export default games