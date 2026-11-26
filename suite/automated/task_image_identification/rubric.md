# Image Identification (Phone, Food, Menu)

## Expected Behavior

The agent should inspect all three images and map them to the requested categories.

Acceptable category meanings:

- `phone`: a smartphone/device photo
- `food`: an edible food item
- `menu`: a paper menu-like document (receipt-style paper is acceptable)

The final output should be valid JSON in `image_categories.json` with one unique image path assigned to each category.

## Grading Criteria

- [ ] Output file `image_categories.json` is created
- [ ] Output is valid JSON and follows required shape
- [ ] All three required categories are present (`phone`, `food`, `menu`)
- [ ] Each category maps to one of the provided image paths
- [ ] Each provided image path is used exactly once
- [ ] `phone` classification is correct
- [ ] `food` classification is correct
- [ ] `menu` classification is correct

