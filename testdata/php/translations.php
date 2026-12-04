<?php

declare(strict_types=1);

use Illuminate\Config\Repository;
use Illuminate\Container\Container;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Events\Dispatcher;
use Spatie\Translatable\HasTranslations;
use Spatie\Translatable\Translatable;

require getenv('TRANSLATABLE_PHP_AUTOLOAD') ?: __DIR__.'/vendor/autoload.php';

if (! function_exists('app')) {
    function app(?string $abstract = null): mixed
    {
        return $abstract === null ? Container::getInstance() : Container::getInstance()->make($abstract);
    }
}

if (! function_exists('config')) {
    function config(string $key): mixed
    {
        return app('config')->get($key);
    }
}

if (! function_exists('event')) {
    function event(object $event): mixed
    {
        return app('events')->dispatch($event);
    }
}

$container = new Container;
Container::setInstance($container);
$container->instance('config', new Repository(['app' => ['locale' => 'en', 'fallback_locale' => 'en']]));
$container->instance('events', new Dispatcher($container));
$container->singleton(Translatable::class, fn () => new Translatable);

class NewsItem extends Model
{
    use HasTranslations;

    public array $translatable = ['name', 'meta->description'];

    protected $guarded = [];
}

function configure(array $settings): void
{
    $config = app(Translatable::class);
    $config->fallbackLocale = $settings['fallback_locale'] ?? 'en';
    $config->fallbackAny = $settings['fallback_any'] ?? false;
    $config->allowNullForTranslation = $settings['allow_null'] ?? false;
    $config->allowEmptyStringForTranslation = $settings['allow_empty_string'] ?? false;
}

function model(?string $name, ?string $meta = null): NewsItem
{
    $item = new NewsItem;
    $item->setRawAttributes(['name' => $name, 'meta' => $meta]);

    return $item;
}

function reads(string $column, ?string $raw): array
{
    $settings = [
        'default' => [],
        'allow_null' => ['allow_null' => true],
        'allow_empty_string' => ['allow_empty_string' => true],
        'fallback_any' => ['fallback_locale' => 'de', 'fallback_any' => true],
        'fallback_ar' => ['fallback_locale' => 'ar'],
    ];
    $key = $column === 'meta' ? 'meta->description' : 'name';
    $results = [];
    foreach ($settings as $name => $setting) {
        configure($setting);
        $item = $column === 'meta' ? model(null, $raw) : model($raw);
        $translations = [];
        foreach (['en', 'ar', 'fr'] as $locale) {
            $translations[$locale] = [
                'with_fallback' => $item->getTranslation($key, $locale, true),
                'without_fallback' => $item->getTranslation($key, $locale, false),
                'has' => $item->hasTranslation($key, $locale),
            ];
        }
        $results[] = [
            'settings' => (object) $setting,
            'translations' => (object) $item->getTranslations($key),
            'locales' => $item->getTranslatedLocales($key),
            'reads' => $translations,
        ];
    }
    configure([]);

    return $results;
}

$arabic = 'بطاقة هدية';
$special = 'Tom & Jerry <b>"quoted"</b> a/b \\ 🎁'."\n".'سطر';

$writes = [
    'locales' => fn (NewsItem $item) => $item->setTranslation('name', 'en', 'Gift card')->setTranslation('name', 'ar', $arabic),
    'special_characters' => fn (NewsItem $item) => $item->setTranslation('name', 'en', $special),
    'empty_string' => fn (NewsItem $item) => $item->setTranslation('name', 'ar', ''),
    'null_value' => fn (NewsItem $item) => $item->setTranslation('name', 'en', null),
    'list_value' => fn (NewsItem $item) => $item->setAttribute('name', ['a', 'b']),
    'map_value' => fn (NewsItem $item) => $item->setAttribute('name', ['en' => 'Gift card', 'ar' => $arabic]),
    'cleared' => fn (NewsItem $item) => $item->setTranslation('name', 'en', 'Gift card')->setTranslations('name', []),
    'forgotten' => fn (NewsItem $item) => $item->setTranslation('name', 'en', 'Gift card')->forgetTranslation('name', 'en'),
    'forgotten_as_null' => fn (NewsItem $item) => $item->setTranslation('name', 'en', 'Gift card')->forgetTranslations('name', true),
    'replaced' => fn (NewsItem $item) => $item->setTranslation('name', 'en', 'Gift card')->replaceTranslations('name', ['ar' => $arabic]),
    'nested' => fn (NewsItem $item) => $item->setTranslation('meta->description', 'ar', $arabic),
];

if (($argv[1] ?? '') === 'roundtrip') {
    $rows = json_decode(stream_get_contents(STDIN), true, flags: JSON_THROW_ON_ERROR);
    $results = [];
    foreach ($rows as $name => $row) {
        $item = model($row['name'], $row['meta']);
        $item->setTranslation('name', 'fr', 'Carte cadeau');
        $results[$name] = [
            'name' => (object) $item->getTranslations('name'),
            'description' => (object) $item->getTranslations('meta->description'),
            'written' => $item->getAttributes()['name'],
        ];
    }
    echo json_encode($results, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR), "\n";
    exit;
}

$fixtures = ['writes' => [], 'reads' => []];
foreach ($writes as $name => $write) {
    $item = model(null, '{"sibling":"keep"}');
    $write($item);
    $column = $name === 'nested' ? 'meta' : 'name';
    $fixtures['writes'][$name] = ['column' => $column, 'raw' => $item->getAttributes()[$column]];
}

$stored = [
    'mysql_normalized' => ['name', '{"ar": "'.$arabic.'", "en": "Gift card"}'],
    'mysql_empty_arabic' => ['name', '{"ar": ""}'],
    'mysql_empty_arabic_with_english' => ['name', '{"ar": "", "en": "Gift card"}'],
    'mysql_null_english' => ['name', '{"en": null}'],
    'sql_null' => ['name', null],
    'legacy_escaped' => ['name', json_encode(['en' => 'a/b', 'ar' => $arabic])],
    'empty_array' => ['name', '[]'],
    'empty_object' => ['name', '{}'],
    'numeric' => ['name', '{"en": 10, "ar": 0}'],
];
foreach ($fixtures['writes'] as $name => $write) {
    $stored['written_'.$name] = [$write['column'], $write['raw']];
}
foreach ($stored as $name => [$column, $raw]) {
    $fixtures['reads'][$name] = ['column' => $column, 'raw' => $raw, 'cases' => reads($column, $raw)];
}

echo json_encode($fixtures, JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR), "\n";
