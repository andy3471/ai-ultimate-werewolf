import { queryParams, type RouteQueryOptions, type RouteDefinition, type RouteFormDefinition } from './../../../../wayfinder'
/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
const RulesController = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: RulesController.url(options),
    method: 'get',
})

RulesController.definition = {
    methods: ["get","head"],
    url: '/rules',
} satisfies RouteDefinition<["get","head"]>

/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
RulesController.url = (options?: RouteQueryOptions) => {
    return RulesController.definition.url + queryParams(options)
}

/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
RulesController.get = (options?: RouteQueryOptions): RouteDefinition<'get'> => ({
    url: RulesController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
RulesController.head = (options?: RouteQueryOptions): RouteDefinition<'head'> => ({
    url: RulesController.url(options),
    method: 'head',
})

/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
const RulesControllerForm = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: RulesController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
RulesControllerForm.get = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: RulesController.url(options),
    method: 'get',
})

/**
* @see \App\Http\Controllers\RulesController::__invoke
* @see app/Http/Controllers/RulesController.php:10
* @route '/rules'
*/
RulesControllerForm.head = (options?: RouteQueryOptions): RouteFormDefinition<'get'> => ({
    action: RulesController.url({
        [options?.mergeQuery ? 'mergeQuery' : 'query']: {
            _method: 'HEAD',
            ...(options?.query ?? options?.mergeQuery ?? {}),
        }
    }),
    method: 'get',
})

RulesController.form = RulesControllerForm

export default RulesController