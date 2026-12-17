<?php
return [
    'backend' => [
        'frontName' => 'admin_getenv'
    ],
    'db' => [
        'table_prefix' => '',
        'connection' => [
            'default' => [
                'host' => getenv('MAGENTO_DB_HOST'),
                'dbname' => getenv('MAGENTO_DB_NAME'),
                'username' => getenv('MAGENTO_DB_USER'),
                'password' => file_get_contents(getenv('MAGENTO_DB_PASSWORD_FILE')),
                'model' => 'mysql4',
                'engine' => 'innodb',
                'initStatements' => 'SET NAMES utf8;',
                'active' => '1'
            ]
        ]
    ]
];
