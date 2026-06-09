package com.starci.search;

// Product is the document shape stored in the products index.
public record Product(
        String id,
        String name,
        String description,
        double price,
        String category,
        int stock
) {
}
