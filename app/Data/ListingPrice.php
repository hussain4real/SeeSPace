<?php

namespace App\Data;

class ListingPrice
{
    /** Four decimal places, independent of a currency's display precision. */
    public const SCALE = 10000;

    public static function units(string $amount): int
    {
        if (! preg_match('/^(0|[1-9][0-9]{0,12})(\.[0-9]{1,4})?$/D', $amount)) {
            throw new \InvalidArgumentException('Invalid fixed-precision amount.');
        }
        [$whole, $fraction] = array_pad(explode('.', $amount, 2), 2, '');

        return ((int) $whole * self::SCALE) + (int) str_pad($fraction, 4, '0');
    }

    public static function amount(int $units): string
    {
        return intdiv($units, self::SCALE).'.'.str_pad((string) ($units % self::SCALE), 4, '0', STR_PAD_LEFT);
    }
}
